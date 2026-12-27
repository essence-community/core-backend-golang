// Package plugin предоставляет систему управления плагинами
// Поддерживает различные типы плагинов: контекст, данные, провайдеры, аутентификация
package plugin

import (
	"fmt"
	"share"
)

// PluginType определяет тип плагина
type PluginType int

// Константы для типов плагинов
const (
	ContextPluginType      PluginType = iota // Плагин контекста (обработка контекста запросов)
	DataPluginType         PluginType = iota // Плагин данных (обработка данных)
	ProviderPluginType     PluginType = iota // Плагин провайдера (предоставление сервисов)
	AuthProviderPluginType PluginType = iota // Плагин провайдера аутентификации
	EventPluginType        PluginType = iota // Плагин событий (обработка событий)
	SchedulerPluginType    PluginType = iota // Плагин планировщика (выполнение задач по расписанию)
)

// String возвращает строковое представление типа плагина
func (p PluginType) String() string {
	switch p {
	case ContextPluginType:
		return "ContextPlugin"
	case DataPluginType:
		return "dataPlugin"
	case ProviderPluginType:
		return "ProviderPlugin"
	case AuthProviderPluginType:
		return "AuthProviderPlugin"
	case EventPluginType:
		return "EventPlugin"
	case SchedulerPluginType:
		return "SchedulerPlugin"
	default:
		return "unknown"
	}
}

// Типы функций инициализации для различных типов плагинов
type InitContextPlugin func(name string, param *share.Config) (ContextPlugin, error)
type InitProviderPlugin func(name string, param *share.Config) (ProviderPlugin, error)
type InitAuthProviderPlugin func(name string, param *share.Config) (AuthProviderPlugin, error)
type InitDataPlugin func(name string, param *share.Config) (DataPlugin, error)

// PluginInit определяет интерфейс для инициализации плагинов
// Каждый плагин должен реализовать методы для создания экземпляров различных типов
type PluginInit interface {
	Name() string                                                                        // Возвращает имя плагина
	PluginType() PluginType                                                              // Возвращает тип плагина
	InitContextPlugin(name string, param *share.Config) (ContextPlugin, error)           // Инициализация плагина контекста
	InitProviderPlugin(name string, param *share.Config) (ProviderPlugin, error)         // Инициализация плагина провайдера
	InitAuthProviderPlugin(name string, param *share.Config) (AuthProviderPlugin, error) // Инициализация плагина аутентификации
	InitDataPlugin(name string, param *share.Config) (DataPlugin, error)                 // Инициализация плагина данных
	InitEventPlugin(name string, param *share.Config) (EventPlugin, error)               // Инициализация плагина событий
	InitSchedulerPlugin(name string, param *share.Config) (SchedulerPlugin, error)       // Инициализация плагина планировщика
	ParamsInfo() ParamsInfo                                                              // Описание параметров. Нет своего — базовое описание типа
}

// NullInitPlugin - реализация PluginInit с поддержкой только одного типа плагина
// Остальные методы возвращают ошибку "unimplemented"
type NullInitPlugin struct {
	name                   string                 // Имя плагина
	pluginType             PluginType             // Тип плагина
	initContextPlugin      InitContextPlugin      // Функция инициализации плагина контекста
	initProviderPlugin     InitProviderPlugin     // Функция инициализации плагина провайдера
	initAuthProviderPlugin InitAuthProviderPlugin // Функция инициализации плагина аутентификации
	initDataPlugin         InitDataPlugin         // Функция инициализации плагина данных
	initEventPlugin        InitEventPlugin        // Функция инициализации плагина событий
	initSchedulerPlugin    InitSchedulerPlugin    // Функция инициализации плагина планировщика
	paramsInfo             ParamsInfo             // Своё описание. nil — базовое описание типа
}

// InitAuthProviderPlugin реализует PluginInit.InitAuthProviderPlugin
func (n *NullInitPlugin) InitAuthProviderPlugin(name string, param *share.Config) (AuthProviderPlugin, error) {
	return n.initAuthProviderPlugin(name, param)
}

// InitContextPlugin реализует PluginInit.InitContextPlugin
func (n *NullInitPlugin) InitContextPlugin(name string, param *share.Config) (ContextPlugin, error) {
	return n.initContextPlugin(name, param)
}

// InitDataPlugin реализует PluginInit.InitDataPlugin
func (n *NullInitPlugin) InitDataPlugin(name string, param *share.Config) (DataPlugin, error) {
	return n.initDataPlugin(name, param)
}

// InitProviderPlugin реализует PluginInit.InitProviderPlugin
func (n *NullInitPlugin) InitProviderPlugin(name string, param *share.Config) (ProviderPlugin, error) {
	return n.initProviderPlugin(name, param)
}

// InitEventPlugin реализует PluginInit.InitEventPlugin
func (n *NullInitPlugin) InitEventPlugin(name string, param *share.Config) (EventPlugin, error) {
	return n.initEventPlugin(name, param)
}

// InitSchedulerPlugin реализует PluginInit.InitSchedulerPlugin
func (n *NullInitPlugin) InitSchedulerPlugin(name string, param *share.Config) (SchedulerPlugin, error) {
	return n.initSchedulerPlugin(name, param)
}

// Name реализует PluginInit.Name
func (n *NullInitPlugin) Name() string {
	return n.name
}

// PluginType реализует PluginInit.PluginType
func (n *NullInitPlugin) PluginType() PluginType {
	return n.pluginType
}

// ParamsInfo реализует PluginInit.ParamsInfo
func (n *NullInitPlugin) ParamsInfo() ParamsInfo {
	info := n.paramsInfo
	if info == nil {
		info = BaseParams(n.pluginType)
	}
	if n.pluginType == SchedulerPluginType {
		return withSchedulerParams(info)
	}
	if n.pluginType == ContextPluginType {
		return withContextParams(info)
	}
	return info
}

// SetParamsInfo задаёт своё описание параметров класса.
func (n *NullInitPlugin) SetParamsInfo(info ParamsInfo) {
	n.paramsInfo = info
}

// NullInitAuthProviderPlugin - заглушка для инициализации плагина аутентификации
// Возвращает ошибку "unimplemented"
func NullInitAuthProviderPlugin(name string, param *share.Config) (AuthProviderPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// NullInitContextPlugin - заглушка для инициализации плагина контекста
// Возвращает ошибку "unimplemented"
func NullInitContextPlugin(name string, param *share.Config) (ContextPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// NullInitDataPlugin - заглушка для инициализации плагина данных
// Возвращает ошибку "unimplemented"
func NullInitDataPlugin(name string, param *share.Config) (DataPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// NullInitProviderPlugin - заглушка для инициализации плагина провайдера
// Возвращает ошибку "unimplemented"
func NullInitProviderPlugin(name string, param *share.Config) (ProviderPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// NewNullInitContextPlugin создает новый NullInitPlugin для плагина контекста
//
// Параметры:
//   - name: Имя плагина
//   - fun: Функция инициализации плагина контекста
//
// Возвращает:
//   - PluginInit: Новый экземпляр плагина с поддержкой только контекста
func NewNullInitContextPlugin(name string, fun InitContextPlugin) PluginInit {
	return &NullInitPlugin{
		name:                   name,
		pluginType:             ContextPluginType,
		initContextPlugin:      fun,
		initProviderPlugin:     NullInitProviderPlugin,
		initAuthProviderPlugin: NullInitAuthProviderPlugin,
		initDataPlugin:         NullInitDataPlugin,
		initEventPlugin:        NullInitEventPlugin,
		initSchedulerPlugin:    NullInitSchedulerPlugin,
	}
}

// NewNullInitDataPlugin создает новый NullInitPlugin для плагина данных
//
// Параметры:
//   - name: Имя плагина
//   - fun: Функция инициализации плагина данных
//
// Возвращает:
//   - PluginInit: Новый экземпляр плагина с поддержкой только данных
func NewNullInitDataPlugin(name string, fun InitDataPlugin) PluginInit {
	return &NullInitPlugin{
		name:                   name,
		pluginType:             DataPluginType,
		initContextPlugin:      NullInitContextPlugin,
		initProviderPlugin:     NullInitProviderPlugin,
		initAuthProviderPlugin: NullInitAuthProviderPlugin,
		initDataPlugin:         fun,
		initEventPlugin:        NullInitEventPlugin,
		initSchedulerPlugin:    NullInitSchedulerPlugin,
	}
}

// NewNullInitProviderPlugin создает новый NullInitPlugin для плагина провайдера
//
// Параметры:
//   - name: Имя плагина
//   - fun: Функция инициализации плагина провайдера
//
// Возвращает:
//   - PluginInit: Новый экземпляр плагина с поддержкой только провайдера
func NewNullInitProviderPlugin(name string, fun InitProviderPlugin) PluginInit {
	return &NullInitPlugin{
		name:                   name,
		pluginType:             ProviderPluginType,
		initContextPlugin:      NullInitContextPlugin,
		initProviderPlugin:     fun,
		initAuthProviderPlugin: NullInitAuthProviderPlugin,
		initDataPlugin:         NullInitDataPlugin,
		initEventPlugin:        NullInitEventPlugin,
		initSchedulerPlugin:    NullInitSchedulerPlugin,
	}
}

// NewNullInitAuthProviderPlugin создает новый NullInitPlugin для плагина аутентификации
//
// Параметры:
//   - name: Имя плагина
//   - fun: Функция инициализации плагина аутентификации
//
// Возвращает:
//   - PluginInit: Новый экземпляр плагина с поддержкой только аутентификации
func NewNullInitAuthProviderPlugin(name string, fun InitAuthProviderPlugin) PluginInit {
	return &NullInitPlugin{
		name:                   name,
		pluginType:             AuthProviderPluginType,
		initContextPlugin:      NullInitContextPlugin,
		initProviderPlugin:     NullInitProviderPlugin,
		initAuthProviderPlugin: fun,
		initDataPlugin:         NullInitDataPlugin,
		initEventPlugin:        NullInitEventPlugin,
		initSchedulerPlugin:    NullInitSchedulerPlugin,
	}
}

// NewNullInitEventPlugin создает NullInitPlugin только для событий.
func NewNullInitEventPlugin(name string, fun InitEventPlugin) PluginInit {
	return &NullInitPlugin{
		name:                   name,
		pluginType:             EventPluginType,
		initContextPlugin:      NullInitContextPlugin,
		initProviderPlugin:     NullInitProviderPlugin,
		initAuthProviderPlugin: NullInitAuthProviderPlugin,
		initDataPlugin:         NullInitDataPlugin,
		initEventPlugin:        fun,
		initSchedulerPlugin:    NullInitSchedulerPlugin,
	}
}

// NewNullInitSchedulerPlugin создает NullInitPlugin только для планировщика.
func NewNullInitSchedulerPlugin(name string, fun InitSchedulerPlugin) PluginInit {
	return &NullInitPlugin{
		name:                   name,
		pluginType:             SchedulerPluginType,
		initContextPlugin:      NullInitContextPlugin,
		initProviderPlugin:     NullInitProviderPlugin,
		initAuthProviderPlugin: NullInitAuthProviderPlugin,
		initDataPlugin:         NullInitDataPlugin,
		initEventPlugin:        NullInitEventPlugin,
		initSchedulerPlugin:    fun,
	}
}
