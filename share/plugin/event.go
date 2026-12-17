package plugin

import (
	"fmt"
	"share"
)

// EventPlugin — плагин событий. Живёт с старта процесса до остановки.
type EventPlugin interface {
	Name() string
	Init(reload bool) error
	Destroy() error
}

// InitEventPlugin создаёт экземпляр event-плагина.
type InitEventPlugin func(name string, param *share.Config) (EventPlugin, error)

// NullInitEventPlugin — заглушка. Возвращает ошибку "unimplemented".
func NullInitEventPlugin(name string, param *share.Config) (EventPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// NullEventPlugin — заглушка для EventPlugin.
type NullEventPlugin struct {
	name  string
	param *share.Config
}

// Destroy реализует EventPlugin.Destroy.
func (n *NullEventPlugin) Destroy() error {
	return nil
}

// Init реализует EventPlugin.Init.
func (n *NullEventPlugin) Init(reload bool) error {
	return nil
}

// Name реализует EventPlugin.Name.
func (n *NullEventPlugin) Name() string {
	return n.name
}

// NewNullEventPlugin создает заглушку event-плагина.
func NewNullEventPlugin(name string, param *share.Config) EventPlugin {
	return &NullEventPlugin{
		name:  name,
		param: param,
	}
}
