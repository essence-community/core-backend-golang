// Package plugin содержит интерфейсы для различных типов плагинов
package plugin

import (
	"share"
	"share/error_gate"
)

// ProviderPlugin определяет интерфейс для плагинов-провайдеров
// Провайдеры предоставляют сервисы и обрабатывают запросы
type ProviderPlugin interface {
	Name() string                                                       // Возвращает имя плагина
	Init(reload bool) error                                             // Инициализация плагина (reload=true при перезагрузке)
	InitContext(context *Context) share.ProcessError                    // Инициализация контекста для обработки
	ProcessStream(context *Context) (*share.Result, share.ProcessError) // Обработка потокового запроса
	ProcessSingle(context *Context) (*share.Result, share.ProcessError) // Обработка одиночного запроса
	Destroy() error                                                     // Очистка ресурсов плагина
}

// NullProviderPlugin - заглушка для ProviderPlugin
// Все методы возвращают пустые значения или ошибки "NOT_IMPLEMENTED"
type NullProviderPlugin struct {
	name  string        // Имя плагина
	param *share.Config // Конфигурация плагина
}

// Destroy реализует ProviderPlugin.Destroy
// Заглушка - всегда возвращает nil
func (n *NullProviderPlugin) Destroy() error {
	return nil
}

// Init реализует ProviderPlugin.Init
// Заглушка - всегда возвращает nil
func (n *NullProviderPlugin) Init(reload bool) error {
	return nil
}

// InitContext реализует ProviderPlugin.InitContext
// Заглушка - всегда возвращает nil
func (n *NullProviderPlugin) InitContext(context *Context) share.ProcessError {
	return nil
}

// Name реализует ProviderPlugin.Name
func (n *NullProviderPlugin) Name() string {
	return n.name
}

// ProcessSingle реализует ProviderPlugin.ProcessSingle
// Заглушка - возвращает ошибку NOT_IMPLEMENTED
func (n *NullProviderPlugin) ProcessSingle(context *Context) (*share.Result, share.ProcessError) {
	return nil, error_gate.NOT_IMPLEMENTED
}

// ProcessStream реализует ProviderPlugin.ProcessStream
// Заглушка - возвращает ошибку NOT_IMPLEMENTED
func (n *NullProviderPlugin) ProcessStream(context *Context) (*share.Result, share.ProcessError) {
	return nil, error_gate.NOT_IMPLEMENTED
}

// NewNullProviderPlugin создает новый NullProviderPlugin
//
// Параметры:
//   - name: Имя плагина
//   - param: Конфигурация плагина
//
// Возвращает:
//   - ProviderPlugin: Новый экземпляр заглушки провайдера
func NewNullProviderPlugin(name string, param *share.Config) ProviderPlugin {
	return &NullProviderPlugin{
		name:  name,
		param: param,
	}
}

// AuthProviderPlugin определяет интерфейс для плагинов аутентификации
// Расширяет ProviderPlugin дополнительными методами для работы с сессиями
type AuthProviderPlugin interface {
	Name() string                                                       // Возвращает имя плагина
	IsMinAnswer() bool                                                  // Возвращает флаг минимального ответа
	BeforeSessionInit(context *Context) error                           // Вызывается перед инициализацией сессии
	AfterSessionInit(context *Context) error                            // Вызывается после инициализации сессии
	Init(reload bool) error                                             // Инициализация плагина
	InitSessionStore(store SessionStore) error                          // Инициализация хранилища сессий
	InitContext(context *Context) share.ProcessError                    // Инициализация контекста
	ProcessAuth(context *Context) (*share.Session, share.ProcessError)  // Обработка аутентификации
	ProcessStream(context *Context) (*share.Result, share.ProcessError) // Обработка потокового запроса
	ProcessSingle(context *Context) (*share.Result, share.ProcessError) // Обработка одиночного запроса
	Destroy() error                                                     // Очистка ресурсов
}

// NullAuthProviderPlugin - заглушка для AuthProviderPlugin
// Реализует все методы интерфейса с пустыми значениями
type NullAuthProviderPlugin struct {
	name        string        // Имя плагина
	param       *share.Config // Конфигурация плагина
	isMinAnswer bool          // Флаг минимального ответа
}

// AfterSessionInit реализует AuthProviderPlugin.AfterSessionInit
// Заглушка - всегда возвращает nil
func (n *NullAuthProviderPlugin) AfterSessionInit(context *Context) error {
	return nil
}

// BeforeSessionInit реализует AuthProviderPlugin.BeforeSessionInit
// Заглушка - всегда возвращает nil
func (n *NullAuthProviderPlugin) BeforeSessionInit(context *Context) error {
	return nil
}

// InitSessionStore реализует AuthProviderPlugin.InitSessionStore
// Заглушка - всегда возвращает nil
func (n *NullAuthProviderPlugin) InitSessionStore(store SessionStore) error {
	return nil
}

// IsMinAnswer реализует AuthProviderPlugin.IsMinAnswer
func (n *NullAuthProviderPlugin) IsMinAnswer() bool {
	return n.isMinAnswer
}

// ProcessAuth реализует AuthProviderPlugin.ProcessAuth
// Заглушка - возвращает ошибку NOT_IMPLEMENTED
func (n *NullAuthProviderPlugin) ProcessAuth(context *Context) (*share.Session, share.ProcessError) {
	return nil, error_gate.NOT_IMPLEMENTED
}

// Destroy реализует AuthProviderPlugin.Destroy
// Заглушка - всегда возвращает nil
func (n *NullAuthProviderPlugin) Destroy() error {
	return nil
}

// Init реализует AuthProviderPlugin.Init
// Заглушка - всегда возвращает nil
func (n *NullAuthProviderPlugin) Init(reload bool) error {
	return nil
}

// InitContext реализует AuthProviderPlugin.InitContext
// Заглушка - всегда возвращает nil
func (n *NullAuthProviderPlugin) InitContext(context *Context) share.ProcessError {
	return nil
}

// Name реализует AuthProviderPlugin.Name
func (n *NullAuthProviderPlugin) Name() string {
	return n.name
}

// ProcessSingle реализует AuthProviderPlugin.ProcessSingle
// Заглушка - возвращает ошибку NOT_IMPLEMENTED
func (n *NullAuthProviderPlugin) ProcessSingle(context *Context) (*share.Result, share.ProcessError) {
	return nil, error_gate.NOT_IMPLEMENTED
}

// ProcessStream реализует AuthProviderPlugin.ProcessStream
// Заглушка - возвращает ошибку NOT_IMPLEMENTED
func (n *NullAuthProviderPlugin) ProcessStream(context *Context) (*share.Result, share.ProcessError) {
	return nil, error_gate.NOT_IMPLEMENTED
}

// NewNullAuthProviderPlugin создает новый NullAuthProviderPlugin
//
// Параметры:
//   - name: Имя плагина
//   - param: Конфигурация плагина
//
// Возвращает:
//   - AuthProviderPlugin: Новый экземпляр заглушки провайдера аутентификации
//
// Особенности:
//   - Читает флаг isMinAnswer из конфигурации
//   - По умолчанию isMinAnswer = false
func NewNullAuthProviderPlugin(name string, param *share.Config) (res AuthProviderPlugin) {
	result := &NullAuthProviderPlugin{
		name:        name,
		param:       param,
		isMinAnswer: false,
	}
	res = result
	if val, ok := param.GetBool("isMinAnswer"); ok {
		result.isMinAnswer = val
	}

	return
}
