// Package share provides a comprehensive configuration management system
// that supports multiple file formats (YAML, JSON, TOML, Properties) and
// environment variables with thread-safe operations.
//
// Основные возможности:
// - Поддержка множественных форматов файлов (YAML, JSON, TOML, Properties)
// - Загрузка переменных окружения с префиксом
// - Потокобезопасные операции с использованием RWMutex
// - Кэширование в двух форматах: плоский map и древовидная структура
// - Автоматическое преобразование типов данных
// - Поддержка вложенных конфигураций через dot notation
// - Глобальный экземпляр конфигурации для удобного доступа
//
// Примеры использования:
//
//	config := share.NewConfig()
//	config.LoadYaml("config.yaml")
//	config.LoadEnv("APP_")
//
//	// Получение значений с автоматическим преобразованием типов
//	host, _ := config.GetString("database.host")
//	port, _ := config.GetInt("database.port")
//	debug, _ := config.GetBool("app.debug")
//
//	// Работа с вложенными конфигурациями
//	dbConfig, _ := config.GetConfig("database")
//	dbHost, _ := dbConfig.GetString("host")
package share

import (
	"sync"

	utils "share/utils"
)

// Config представляет менеджер конфигурации, который обеспечивает потокобезопасный доступ
// к данным конфигурации из различных источников (файлы, переменные окружения и т.д.)
//
// Структура содержит:
// - m: RWMutex для обеспечения потокобезопасности операций чтения/записи
// - cache: Плоский map для хранения пар ключ-значение конфигурации
// - treeCache: Кэш древовидной структуры для вложенных конфигураций
type Config struct {
	m     sync.RWMutex    // Read-write mutex for thread safety
	cache *utils.ValueMap // Flat map for storing configuration key-value pairs
}

// globalConfig - глобальный экземпляр конфигурации по умолчанию
// Используется для удобного доступа к конфигурации из любой части приложения
var globalConfig = NewConfig()

// NewConfig создает и возвращает новый экземпляр Config с инициализированными кэшами
//
// Возвращает:
//   - *Config: Новый экземпляр конфигурации с пустыми кэшами
func NewConfig() *Config {
	return &Config{
		cache: utils.NewValueMap(),
	}
}

// GetConfig возвращает глобальный экземпляр конфигурации
//
// Возвращает:
//   - *Config: Глобальный экземпляр конфигурации
func GetConfig() *Config {
	return globalConfig
}

// Get извлекает значение конфигурации по ключу. Поддерживает как прямой доступ по ключу,
// так и доступ к вложенным ключам через dot notation (например, "database.host").
//
// Параметры:
//   - key: Ключ конфигурации (поддерживает dot notation для вложенных структур)
//
// Возвращает:
//   - utils.Value: Значение конфигурации
//   - bool: Флаг существования ключа
//
// Примеры:
//
//	value, exists := config.Get("database.host")
//	value, exists := config.Get("app.settings.debug")
func (c *Config) Get(key string) (utils.Value, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.Get(key)
}

// Set сохраняет значение конфигурации по ключу. Значение может быть любого типа
// и будет преобразовано в плоскую структуру внутреннего кэша.
//
// Параметры:
//   - key: Ключ конфигурации
//   - value: Значение для сохранения (любого типа)
//
// Примеры:
//
//	config.Set("database.host", "localhost")
//	config.Set("app.port", 8080)
//	config.Set("debug", true)
func (c *Config) Set(key string, value utils.Value) {
	c.m.Lock()
	defer c.m.Unlock()
	c.cache.Set(key, value)
}

// GetAll возвращает копию всех данных конфигурации в формате плоского map
//
// Возвращает:
//   - utils.ValueMap: Копия всех данных конфигурации
func (c *Config) GetAll() (res *utils.ValueMap) {
	c.m.RLock()
	defer c.m.RUnlock()
	res = c.cache.GetAll()
	return res
}

// GetAllTree возвращает копию всех данных конфигурации в формате древовидной структуры
//
// Возвращает:
//   - map[string]utils.Value: Копия всех данных конфигурации в древовидном формате
func (c *Config) GetAllTree() (res map[string]utils.Value) {
	c.m.RLock()
	defer c.m.RUnlock()
	res = c.cache.GetAllTree()
	return res
}

// GetAllJson возвращает все данные конфигурации в виде JSON строки в плоском формате
//
// Возвращает:
//   - string: JSON строка с данными конфигурации
func (c *Config) GetAllJson() string {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.GetAllJson()
}

// GetAllTreeJson возвращает все данные конфигурации в виде JSON строки в древовидном формате
//
// Возвращает:
//   - string: JSON строка с данными конфигурации в древовидном формате
func (c *Config) GetAllTreeJson() string {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.GetAllTreeJson()
}

// SetAll устанавливает несколько значений конфигурации из map
//
// Параметры:
//   - cache: Map с ключами и значениями для установки
//
// Пример:
//
//	config.SetAll(map[string]utils.Value{
//	    "database.host": "localhost",
//	    "database.port": 5432,
//	    "app.debug": true,
//	})
func (c *Config) SetAll(cache map[string]utils.Value) {
	c.m.Lock()
	defer c.m.Unlock()
	c.cache.SetAll(cache)
}

// GetString извлекает значение конфигурации как строку. Выполняет автоматическое
// преобразование типов для различных типов данных (int, float64, bool и т.д.).
//
// Параметры:
//   - key: Ключ конфигурации
//
// Возвращает:
//   - string: Строковое значение
//   - bool: Флаг существования ключа
//
// Поддерживаемые преобразования:
//   - string -> string
//   - int -> string (strconv.Itoa)
//   - float64 -> string (strconv.FormatFloat)
//   - bool -> string ("true"/"false")
//   - []byte -> string
//   - map -> JSON string
//   - slice -> JSON string
func (c *Config) GetString(key string) (string, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.GetString(key)
}

// GetByte извлекает значение конфигурации как срез байтов. Аналогично GetString,
// но возвращает []byte вместо string.
//
// Параметры:
//   - key: Ключ конфигурации
//
// Возвращает:
//   - []byte: Срез байтов
//   - bool: Флаг существования ключа
func (c *Config) GetByte(key string) ([]byte, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.GetByte(key)
}

// GetInt извлекает значение конфигурации как целое число. Поддерживает преобразование
// из строк и float64.
//
// Параметры:
//   - key: Ключ конфигурации
//
// Возвращает:
//   - int: Целое число
//   - bool: Флаг существования ключа
//
// Поддерживаемые преобразования:
//   - string -> int (strconv.Atoi)
//   - int -> int
//   - float64 -> int (truncation)
func (c *Config) GetInt(key string) (int, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.GetInt(key)
}

// GetBool извлекает значение конфигурации как булево значение. Поддерживает преобразование
// из строк, int и float64.
//
// Параметры:
//   - key: Ключ конфигурации
//
// Возвращает:
//   - bool: Булево значение
//   - bool: Флаг существования ключа
//
// Поддерживаемые преобразования:
//   - string -> bool (strconv.ParseBool)
//   - int/float64 -> bool (1=true, 0=false)
//   - bool -> bool
func (c *Config) GetBool(key string) (bool, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.GetBool(key)
}

// GetTable извлекает значение конфигурации как map[string]utils.Value.
// Поддерживает преобразование из map[string]any и JSON строк.
//
// Параметры:
//   - key: Ключ конфигурации
//
// Возвращает:
//   - map[string]utils.Value: Map значений
//   - bool: Флаг существования ключа
func (c *Config) GetTable(key string) (map[string]utils.Value, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.GetTable(key)
}

// GetTableArray извлекает значение конфигурации как срез maps.
// Поддерживает преобразование из []map[string]any и JSON строк.
//
// Параметры:
//   - key: Ключ конфигурации
//
// Возвращает:
//   - []map[string]utils.Value: Срез maps
//   - bool: Флаг существования ключа
func (c *Config) GetTableArray(key string) ([]map[string]utils.Value, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.GetTableArray(key)
}

// GetArray извлекает значение конфигурации как срез utils.Value.
// Поддерживает преобразование из []any, JSON строк и maps (преобразует в массив значений).
//
// Параметры:
//   - key: Ключ конфигурации
//
// Возвращает:
//   - []utils.Value: Срез значений
//   - bool: Флаг существования ключа
func (c *Config) GetArray(key string) ([]utils.Value, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.GetArray(key)
}

// GetFloat извлекает значение конфигурации как float64. Поддерживает преобразование
// из строк и int.
//
// Параметры:
//   - key: Ключ конфигурации
//
// Возвращает:
//   - float64: Число с плавающей точкой
//   - bool: Флаг существования ключа
func (c *Config) GetFloat(key string) (float64, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.GetFloat(key)
}

// GetStringArray извлекает значение конфигурации как срез строк.
// Поддерживает преобразование из []any, []utils.Value, JSON строк, строк с разделителями-запятыми,
// и maps (возвращает ключи как строки).
//
// Параметры:
//   - key: Ключ конфигурации
//
// Возвращает:
//   - []string: Срез строк
//   - bool: Флаг существования ключа
func (c *Config) GetStringArray(key string) ([]string, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.GetStringArray(key)
}

// GetConfig извлекает значение конфигурации как новый экземпляр Config.
// Полезно для создания вложенных объектов конфигурации.
//
// Параметры:
//   - key: Ключ конфигурации
//
// Возвращает:
//   - *Config: Новый экземпляр конфигурации
//   - bool: Флаг существования ключа
//
// Пример:
//
//	dbConfig, exists := config.GetConfig("database")
//	if exists {
//	    host, _ := dbConfig.GetString("host")
//	    port, _ := dbConfig.GetInt("port")
//	}
func (c *Config) GetConfig(key string) (*Config, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	if v, ok := c.GetTable(key); ok {
		conf := NewConfig()
		conf.cache.SetAll(v)
		return conf, true
	}
	return nil, false
}

// GetConfigArray извлекает значение конфигурации как срез экземпляров Config.
// Полезно для создания множественных вложенных объектов конфигурации.
//
// Параметры:
//   - key: Ключ конфигурации
//
// Возвращает:
//   - []*Config: Срез экземпляров конфигурации
//   - bool: Флаг существования ключа
func (c *Config) GetConfigArray(key string) ([]*Config, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	if v, ok := c.GetArray(key); ok {
		res := make([]*Config, 0)
		for _, item := range v {
			switch m := item.(type) {
			case map[string]utils.Value:
				conf := NewConfig()
				conf.cache.SetAll(m)
				res = append(res, conf)
			case map[string]any:
				conf := NewConfig()
				conf.cache.LoadMap(m)
				res = append(res, conf)
			}
		}
		return res, true
	}
	return nil, false
}

// GetValueToAny извлекает значение как any с автоматическим преобразованием типов
//
// Параметры:
//   - key: Ключ для поиска
//   - obj: Объект для преобразования
//
// Возвращает:
//   - bool: Флаг успешности преобразования
func (c *Config) GetValueToAny(key string, obj any) bool {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.cache.GetValueToAny(key, obj)
}

// LoadFile загружает конфигурацию из файла на основе его расширения.
// Поддерживает форматы .yaml, .yml, .json, .toml и .properties.
//
// Параметры:
//   - path: Путь к файлу конфигурации
//
// Возвращает:
//   - error: Ошибка загрузки, если таковая имеется
//
// Поддерживаемые форматы:
//   - .yaml/.yml -> YAML
//   - .json -> JSON
//   - .toml -> TOML
//   - .properties -> Properties
func (c *Config) LoadFile(path string) error {
	c.m.Lock()
	defer c.m.Unlock()
	return c.cache.LoadFile(path)
}

// LoadYamlString загружает конфигурацию из YAML строки
//
// Параметры:
//   - data: YAML строка для парсинга
//
// Возвращает:
//   - error: Ошибка парсинга, если таковая имеется
func (c *Config) LoadYamlString(data string) error {
	c.m.Lock()
	defer c.m.Unlock()
	return c.cache.LoadYamlString(data)
}

// LoadYaml загружает конфигурацию из YAML файла
//
// Параметры:
//   - path: Путь к YAML файлу
//
// Возвращает:
//   - error: Ошибка загрузки, если таковая имеется
func (c *Config) LoadYaml(path string) error {
	c.m.Lock()
	defer c.m.Unlock()
	return c.cache.LoadYaml(path)
}

// LoadTomlString загружает конфигурацию из TOML строки
//
// Параметры:
//   - data: TOML строка для парсинга
//
// Возвращает:
//   - error: Ошибка парсинга, если таковая имеется
func (c *Config) LoadTomlString(data string) error {
	c.m.Lock()
	defer c.m.Unlock()
	return c.cache.LoadYamlString(data)
}

// LoadToml загружает конфигурацию из TOML файла
//
// Параметры:
//   - path: Путь к TOML файлу
//
// Возвращает:
//   - error: Ошибка загрузки, если таковая имеется
func (c *Config) LoadToml(path string) error {
	c.m.Lock()
	defer c.m.Unlock()
	return c.cache.LoadToml(path)
}

// LoadJsonString загружает конфигурацию из JSON строки
//
// Параметры:
//   - data: JSON строка для парсинга
//
// Возвращает:
//   - error: Ошибка парсинга, если таковая имеется
func (c *Config) LoadJsonString(data string) error {
	c.m.Lock()
	defer c.m.Unlock()
	return c.cache.LoadJsonString(data)
}

// LoadJSON загружает конфигурацию из JSON файла
//
// Параметры:
//   - path: Путь к JSON файлу
//
// Возвращает:
//   - error: Ошибка загрузки, если таковая имеется
func (c *Config) LoadJSON(path string) error {
	c.m.Lock()
	defer c.m.Unlock()
	return c.cache.LoadJSON(path)
}

// LoadPropertiesString загружает конфигурацию из строки в формате properties
// Формат properties: key=value, по одному на строку
//
// Параметры:
//   - data: Строка в формате properties для парсинга
//
// Возвращает:
//   - error: Ошибка парсинга, если таковая имеется
//
// Пример формата:
//
//	database.host=localhost
//	database.port=5432
//	app.debug=true
func (c *Config) LoadPropertiesString(data string) error {
	c.m.Lock()
	defer c.m.Unlock()
	return c.cache.LoadPropertiesString(data)
}

// LoadProperties загружает конфигурацию из файла properties
// Формат properties: key=value, по одному на строку
//
// Параметры:
//   - path: Путь к файлу properties
//
// Возвращает:
//   - error: Ошибка загрузки, если таковая имеется
func (c *Config) LoadProperties(path string) error {
	c.m.Lock()
	defer c.m.Unlock()
	return c.cache.LoadProperties(path)
}

// LoadEnv загружает переменные окружения в конфигурацию
//
// Параметры:
//   - prefix: Загружать только переменные окружения, начинающиеся с этого префикса
//
// Возвращает:
//   - error: Ошибка загрузки, если таковая имеется
//
// Особенности:
//   - Преобразует имена переменных окружения в нижний регистр
//   - Заменяет подчеркивания на точки для создания иерархической структуры
//   - Добавляет все переменные окружения в global.env
//   - Добавляет временную директорию в tmp
//
// Пример:
//
//	config.LoadEnv("APP_")
//	// APP_DATABASE_HOST -> database.host
//	// APP_DEBUG -> debug
func (c *Config) LoadEnv(prefix string) error {
	c.m.Lock()
	defer c.m.Unlock()
	return c.cache.LoadEnv(prefix)
}

// LoadMap загружает конфигурацию из map[string]any
//
// Параметры:
//   - data: Map с данными конфигурации
//
// Возвращает:
//   - error: Ошибка загрузки, если таковая имеется
//
// Пример:
//
//	config.LoadMap(map[string]any{
//	    "database": map[string]any{
//	        "host": "localhost",
//	        "port": 5432,
//	    },
//	    "app": map[string]any{
//	        "debug": true,
//	    },
//	})
func (c *Config) LoadMap(data map[string]any) error {
	c.m.Lock()
	defer c.m.Unlock()
	return c.cache.LoadMap(data)
}
