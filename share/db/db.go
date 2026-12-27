// Package db предоставляет абстракцию для работы с различными базами данных
// Поддерживает PostgreSQL и Oracle с единым интерфейсом
package db

import (
	"context"
	"fmt"
	"regexp"
	"share"
	"strconv"
	"strings"
	"sync"
	"time"
)

// schemaIdent — допустимое имя схемы: буква или _, дальше буквы, цифры, _, $ и #.
var schemaIdent = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_$#]*$`)

// schemaFrom читает schema из конфига и проверяет, что это идентификатор БД.
func schemaFrom(param *share.Config) (string, error) {
	val, ok := param.GetString("schema")
	if !ok {
		return "", nil
	}
	val = strings.TrimSpace(val)
	if val == "" {
		return "", nil
	}
	if !schemaIdent.MatchString(val) {
		return "", fmt.Errorf("invalid schema")
	}
	return val, nil
}

// queryTimeoutFrom читает queryTimeout. Число — секунды, строка с единицей — длительность Go.
// Нет ключа, пустое значение, ноль и отрицательное не ограничивают запрос.
func queryTimeoutFrom(param *share.Config) time.Duration {
	if param == nil {
		return 0
	}
	s, ok := param.GetString("queryTimeout")
	if !ok {
		return 0
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	if n, err := strconv.Atoi(s); err == nil {
		if n > 0 {
			return time.Duration(n) * time.Second
		}
		return 0
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0
	}
	return d
}

// withQueryTimeout ставит таймаут контекста, если queryTimeout задан.
func withQueryTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if d <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, d)
}

// schemaPtr возвращает проверенную schema или nil, если ключ пустой.
func schemaPtr(param *share.Config) (*string, error) {
	val, err := schemaFrom(param)
	if err != nil || val == "" {
		return nil, err
	}
	return &val, nil
}

// DBType определяет тип базы данных
type DBType int

// Константы для типов баз данных
const (
	PostgresType DBType = iota // PostgreSQL
	OracleType   DBType = iota // Oracle
)

// String возвращает строковое представление типа базы данных
func (d DBType) String() string {
	switch d {
	case PostgresType:
		return "Postgres"
	case OracleType:
		return "Oracle"
	default:
		return "Unknown"
	}
}

// FromString преобразует строку в тип базы данных
//
// Параметры:
//   - s: Строка с названием типа БД
//
// Возвращает:
//   - DBType: Тип базы данных или -1 если не найден
//
// Поддерживаемые значения:
//   - "postgres", "postgresql" -> PostgresType
//   - "oracle" -> OracleType
func FromString(s string) DBType {
	switch s {
	case "postgres", "postgresql":
		return PostgresType
	case "oracle":
		return OracleType
	default:
		return -1
	}
}

// ResultConnection представляет результат выполнения запроса
// Содержит канал для получения данных и метаданные
type ResultConnection struct {
	Result   chan map[string]any // Канал для получения результатов запроса
	Metadata map[string]any      // Метаданные операции (время выполнения, количество строк и т.д.)
}

// OptionHandler содержит опции для обработки запросов
type OptionHandler struct {
	IsStream bool // Если true, результаты возвращаются потоково через канал
}

// NewOptionHandler создает новый обработчик опций с настройками по умолчанию
//
// Возвращает:
//   - OptionHandler: Обработчик с включенным потоковым режимом
func NewOptionHandler() OptionHandler {
	return OptionHandler{
		IsStream: true,
	}
}

// Connection представляет соединение с базой данных
// Определяет интерфейс для работы с транзакциями и запросами
type Connection interface {
	GetType() DBType
	GetSchema() *string                                                                        // Возвращает тип базы данных
	StartTx() error                                                                            // Начинает транзакцию
	HandleResultWithQuery(context.Context, Query, OptionHandler) (*ResultConnection, error)    // Выполняет запрос с потоковым результатом
	HandleSingleWithQuery(context.Context, Query, OptionHandler) (map[string]any, bool, error) // Выполняет запрос и возвращает одну запись
	HandleArrayWithQuery(context.Context, Query, OptionHandler) ([]map[string]any, error)      // Выполняет запрос и возвращает массив записей
	Commit() error                                                                             // Подтверждает транзакцию
	RollBack() error                                                                           // Откатывает транзакцию
	Close() error                                                                              // Закрывает соединение
	Release() error                                                                            // Освобождает соединение в пуле
}

// DataSource представляет источник данных (база данных)
// Определяет интерфейс для получения соединений и выполнения запросов
type DataSource interface {
	GetType() DBType // Возвращает тип базы данных
	GetParam() *share.Config
	GetSchema() *string                                                                        // Возвращает конфигурацию источника данных
	GetConnection() (Connection, error)                                                        // Получает соединение с базой данных
	Ping() bool                                                                                // Проверяет доступность базы данных
	HandleResultWithQuery(context.Context, Query, OptionHandler) (*ResultConnection, error)    // Выполняет запрос с потоковым результатом
	HandleSingleWithQuery(context.Context, Query, OptionHandler) (map[string]any, bool, error) // Выполняет запрос и возвращает одну запись
	HandleArrayWithQuery(context.Context, Query, OptionHandler) ([]map[string]any, error)      // Выполняет запрос и возвращает массив записей
}

// DataSourceManager управляет источниками данных
// Потокобезопасный менеджер для создания и кэширования соединений с БД
type DataSourceManager struct {
	sync.Mutex
	sync.Once
	dataSource map[string]DataSource // Кэш источников данных по имени
}

// globalDataSourceManager - глобальный экземпляр менеджера источников данных
var globalDataSourceManager = DataSourceManager{
	dataSource: make(map[string]DataSource),
}

// GetDataSourceManager возвращает глобальный менеджер источников данных
//
// Возвращает:
//   - *DataSourceManager: Глобальный менеджер источников данных
func GetDataSourceManager() *DataSourceManager {
	globalDataSourceManager.Lock()
	defer globalDataSourceManager.Unlock()
	return &globalDataSourceManager
}

// GetDataSource получает источник данных по имени
// Если источник не найден в кэше, создает новый на основе конфигурации
//
// Параметры:
//   - name: Имя источника данных
//
// Возвращает:
//   - DataSource: Источник данных
//   - error: Ошибка, если источник не найден или не может быть создан
//
// Пример:
//
//	ds, err := GetDataSourceManager().GetDataSource("main_db")
func (d *DataSourceManager) GetDataSource(name string) (DataSource, error) {
	if name == "" {
		return nil, fmt.Errorf("%s", "Not found empty name data source")
	}
	d.Lock()
	ds, ok := d.dataSource[name]
	d.Unlock()
	if ok {
		return ds, nil
	}
	if arr, ok := share.GetConfig().GetConfigArray("dataSource"); ok {
		for _, conf := range arr {
			if disable, ok := conf.GetBool("disable"); ok && disable {
				continue
			}
			if nameKey, ok := conf.GetString("name"); ok && strings.Compare(nameKey, name) == 0 {
				if typeDBString, ok := conf.GetString("type"); ok {
					return d.AddDataSource(name, FromString(typeDBString), conf)
				}
			}
		}
	}
	return nil, fmt.Errorf("Not found data source %s", name)
}

// getPlugin создает источник данных на основе типа и параметров
//
// Параметры:
//   - name: Имя источника данных
//   - typeDs: Тип базы данных
//   - param: Конфигурация источника данных
//
// Возвращает:
//   - DataSource: Созданный источник данных
//   - error: Ошибка создания
func getPlugin(name string, typeDs DBType, param *share.Config) (DataSource, error) {
	// Эта функция должна быть реализована для получения плагина на основе имени и типа
	// Пока что возвращаем nil и отсутствие ошибки
	switch typeDs {
	case PostgresType:
		return NewPostgres(name, param)
	case OracleType:
		return NewOracle(name, param)
	default:
		return nil, fmt.Errorf("unknown data source type")
	}
}

// AddDataSource добавляет новый источник данных в менеджер
//
// Параметры:
//   - name: Имя источника данных
//   - typeDs: Тип базы данных
//   - param: Конфигурация источника данных
//
// Возвращает:
//   - DataSource: Созданный или существующий источник данных
//   - error: Ошибка создания
func (d *DataSourceManager) AddDataSource(name string, typeDs DBType, param *share.Config) (DataSource, error) {
	d.Lock()
	defer d.Unlock()
	if ds, ok := d.dataSource[name]; ok {
		return ds, nil
	}
	ds, err := getPlugin(name, typeDs, param)
	if err != nil {
		return nil, err
	}
	if ds == nil {
		return nil, fmt.Errorf("empty data source %s", name)
	}
	d.dataSource[name] = ds
	return ds, nil
}

// NewResultConnection создает новый объект результата соединения
//
// Возвращает:
//   - *ResultConnection: Новый объект результата с инициализированными полями
func NewResultConnection() *ResultConnection {
	return &ResultConnection{
		Result:   make(chan map[string]any),
		Metadata: make(map[string]any),
	}
}

// GetResultArray читает все результаты из канала и возвращает их как массив
//
// Возвращает:
//   - []map[string]any: Массив всех результатов
func (r *ResultConnection) GetResultArray() (res []map[string]any) {
	res = make([]map[string]any, 0)
	for {
		val, ok := <-r.Result
		if !ok {
			break
		}
		res = append(res, val)
	}
	return
}

// GetFirst получает первый результат из канала
// Автоматически запускает асинхронное чтение остальных результатов
//
// Возвращает:
//   - map[string]any: Первый результат
//   - bool: Флаг успешного получения
func (r *ResultConnection) GetFirst() (first map[string]any, ok bool) {
	first, ok = <-r.Result
	if ok {
		r.AsyncReadResult()
	}
	return
}

// AsyncReadResult асинхронно читает все оставшиеся результаты из канала
// Используется для очистки канала и предотвращения блокировки
func (res *ResultConnection) AsyncReadResult() {
	go func() {
		for {
			_, ok := <-res.Result
			if !ok {
				break
			}
		}
	}()
}
