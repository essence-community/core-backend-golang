// Package plugin содержит систему контекста для обработки запросов
package plugin

import (
	"context"
	"net/http"
	"share"
	"share/db"
	"share/error_gate"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ActionType определяет тип действия для обработки запроса
type ActionType int

// Константы для типов действий
const (
	StreamAction   ActionType = iota // Потоковое действие (SQL запросы)
	SingleAction   ActionType = iota // Одиночное действие (DML операции)
	AuthAction     ActionType = iota // Действие аутентификации
	UploadAction   ActionType = iota // Загрузка файлов
	DownloadAction ActionType = iota // Скачивание файлов
	RawAction      ActionType = iota // Сырые данные
	UnknownAction  ActionType = iota // Неизвестное действие
)

// String возвращает строковое представление типа действия
func (a ActionType) String() string {
	switch a {
	case StreamAction:
		return "stream"
	case SingleAction:
		return "single"
	case AuthAction:
		return "auth"
	case UploadAction:
		return "upload"
	case DownloadAction:
		return "download"
	case RawAction:
		return "raw"
	default:
		return "unknown"
	}
}

// FromStringAction преобразует строку в тип действия
//
// Параметры:
//   - s: Строка с названием действия
//
// Возвращает:
//   - ActionType: Тип действия
//
// Поддерживаемые значения:
//   - "stream", "streaming", "sql" -> StreamAction
//   - "single", "dml" -> SingleAction
//   - "auth" -> AuthAction
//   - "upload" -> UploadAction
//   - "download", "file" -> DownloadAction
//   - "raw", "getfile" -> RawAction
func FromStringAction(s string) ActionType {
	switch s {
	case "stream", "streaming", "sql":
		return StreamAction
	case "single", "dml":
		return SingleAction
	case "auth":
		return AuthAction
	case "upload":
		return UploadAction
	case "download", "file":
		return DownloadAction
	case "raw", "getfile":
		return RawAction
	default:
		return UnknownAction
	}
}

// ContextPlugin определяет интерфейс для плагинов контекста
// Плагины контекста обрабатывают и модифицируют контекст запросов
type ContextPlugin interface {
	Name() string                                                   // Возвращает имя плагина
	Init(reload bool) error                                         // Инициализация плагина
	Destroy() error                                                 // Очистка ресурсов
	InitContext(*Context) (*share.Result, share.ProcessError)       // Инициализация контекста
	HandleResult(*share.Result) (*share.Result, share.ProcessError) // Обработка результата
}

// NullContextPlugin - заглушка для ContextPlugin
// Реализует все методы интерфейса с пустыми значениями
type NullContextPlugin struct {
	name  string        // Имя плагина
	param *share.Config // Конфигурация плагина
}

// Destroy реализует ContextPlugin.Destroy
// Заглушка - всегда возвращает nil
func (n *NullContextPlugin) Destroy() error {
	return nil
}

// HandleResult реализует ContextPlugin.HandleResult
// Заглушка - всегда возвращает nil
func (n *NullContextPlugin) HandleResult(*share.Result) (*share.Result, share.ProcessError) {
	return nil, nil
}

// Init реализует ContextPlugin.Init
// Заглушка - всегда возвращает nil
func (n *NullContextPlugin) Init(reload bool) error {
	return nil
}

// InitContext реализует ContextPlugin.InitContext
// Заглушка - возвращает ошибку NOT_IMPLEMENTED
func (n *NullContextPlugin) InitContext(*Context) (*share.Result, share.ProcessError) {
	return nil, error_gate.NOT_IMPLEMENTED
}

// Name реализует ContextPlugin.Name
func (n *NullContextPlugin) Name() string {
	return n.name
}

// NewNullContextPlugin создает новый NullContextPlugin
//
// Параметры:
//   - name: Имя плагина
//   - param: Конфигурация плагина
//
// Возвращает:
//   - ContextPlugin: Новый экземпляр заглушки контекста
func NewNullContextPlugin(name string, param *share.Config) ContextPlugin {
	return &NullContextPlugin{
		name:  name,
		param: param,
	}
}

// Context представляет контекст обработки HTTP запроса
// Содержит всю информацию о запросе, сессии, параметрах и настройках
type Context struct {
	Ctx              context.Context   `json:"-"`                 // Go контекст (не сериализуется)
	RequestID        uuid.UUID         `json:"request_id"`        // Уникальный идентификатор запроса
	Params           map[string]any    `json:"params"`            // Параметры запроса
	RequestHeaders   http.Header       `json:"headers"`           // Заголовки HTTP запроса
	ResponseMetadata map[string]any    `json:"response_metadata"` // Метаданные ответа
	ResponseHeaders  http.Header       `json:"response_headers"`  // Заголовки HTTP ответа
	QueryParams      map[string]string `json:"query_params"`      // Параметры URL запроса
	Method           string            `json:"method"`            // HTTP метод (GET, POST, etc.)
	QueryName        string            `json:"query_name"`        // Имя SQL запроса
	ProviderName     string            `json:"provider_name"`     // Имя провайдера
	Action           ActionType        `json:"action"`            // Тип действия
	ResponseCode     int               `json:"response_code"`     // HTTP код ответа
	Accepted         []string          `json:"accepted"`          // Принимаемые типы контента
	PluginName       []string          `json:"plugin_name"`       // Список плагинов для обработки
	SessionId        uuid.UUID         `json:"session_id"`        // Идентификатор сессии
	StartRequest     time.Time         `json:"-"`                 // Время начала обработки запроса (не сериализуется)
	ContextPlugin    ContextPlugin     `json:"-"`                 // Плагин контекста (не сериализуется)
	Query            db.Query          `json:"-"`                 // SQL запрос (не сериализуется)
	Session          *share.Session    `json:"-"`                 // Сессия пользователя (не сериализуется)
	SessionStore     SessionStore      `json:"-"`                 // Хранилище сессий (не сериализуется)
	TimeZone         *time.Location    `json:"-"`                 // Временная зона (не сериализуется)
	DateFormat       string            `json:"-"`                 // Формат даты (не сериализуется)
	Logger           *zap.Logger       `json:"-"`                 // Логгер (не сериализуется)
}

// NewContext создает новый контекст с инициализированными полями
//
// Возвращает:
//   - Context: Новый контекст с настройками по умолчанию
//
// Особенности:
//   - Генерирует уникальный RequestID
//   - Устанавливает время начала запроса
//   - Инициализирует все map и slice
//   - Устанавливает значения по умолчанию
func NewContext() Context {
	requestID := uuid.New()
	logger := zap.L().With(zap.String("requestID", requestID.String()))
	return Context{
		RequestID:        requestID,
		StartRequest:     time.Now(),
		Params:           make(map[string]any),
		RequestHeaders:   make(map[string][]string),
		ResponseMetadata: make(map[string]any),
		ResponseHeaders:  make(map[string][]string),
		QueryParams:      make(map[string]string),
		Method:           "",
		QueryName:        "",
		ProviderName:     "",
		Action:           StreamAction,
		Accepted:         []string{"application/json"},
		PluginName:       make([]string, 0),
		ResponseCode:     200,
		ContextPlugin:    nil,
		Query:            db.NewQuery(""),
		Session:          nil,
		SessionId:        uuid.Nil,
		SessionStore:     nil,
		Ctx:              context.Background(),
		TimeZone:         share.TIMEZONE_LOCATION,
		DateFormat:       share.JSON_DATE_FORMAT_DEFAULT,
		Logger:           logger,
	}
}

// InitQuery инициализирует SQL запрос из параметров контекста
//
// Особенности:
//   - Разделяет параметры на входные и выходные (по префиксу "out_")
//   - Добавляет данные сессии с префиксами "sess_" и "psess_"
//   - Добавляет заголовки HTTP запроса с префиксом "request_header_"
//   - Добавляет session_id в параметры запроса
func (c *Context) InitQuery() {
	for key, val := range c.Params {
		if strings.HasPrefix(key, share.OUT_PARAM_PREFIX) {
			(*c.Query.GetOutput())[key[4:]] = val
		} else {
			(*c.Query.GetInput())[key] = val
		}
	}
	if c.Session != nil {
		for key, val := range c.Session.Data {
			(*c.Query.GetInput())[share.SESSION_PARAM_PREFIX+key] = val
		}
		for key, val := range c.Session.PrivateData {
			(*c.Query.GetInput())[share.SESSION_PARAM_PRIVATE_PREFIX+key] = val
		}
		(*c.Query.GetInput())[share.SESSION_PARAM_PREFIX+"session_id"] = c.SessionId.String()
	}
	for key, val := range c.RequestHeaders {
		if len(val) == 1 {
			(*c.Query.GetInput())[share.HEADER_PARAM_PREFIX+key] = val[0]
		} else {
			(*c.Query.GetInput())[share.HEADER_PARAM_PREFIX+key] = val
		}
	}
}

// StringToDate преобразует строку в дату с учетом настроек контекста
//
// Параметры:
//   - value: Строка с датой
//
// Возвращает:
//   - time.Time: Преобразованная дата
//   - bool: Флаг успешного преобразования
//
// Поддерживаемые форматы:
//   - Формат из контекста (DateFormat)
//   - RFC3339 формат
func (c *Context) StringToDate(value string) (res time.Time, ok bool) {
	if val, err := time.ParseInLocation(c.DateFormat, value, c.TimeZone); err == nil {
		return val, true
	}
	if val, err := time.Parse(time.RFC3339, value); err == nil {
		return val, true
	}
	if val, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return val, true
	}
	return time.Time{}, false
}
