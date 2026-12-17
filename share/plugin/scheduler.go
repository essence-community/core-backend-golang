package plugin

import (
	"fmt"
	"share"
)

// SchedulerPlugin — плагин расписания. Execute вызывает рантайм по cron.
type SchedulerPlugin interface {
	Name() string
	Init(reload bool) error
	Destroy() error
	Execute()
}

// InitSchedulerPlugin создаёт экземпляр scheduler-плагина.
type InitSchedulerPlugin func(name string, param *share.Config) (SchedulerPlugin, error)

// NullInitSchedulerPlugin — заглушка. Возвращает ошибку "unimplemented".
func NullInitSchedulerPlugin(name string, param *share.Config) (SchedulerPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// NullSchedulerPlugin — заглушка для SchedulerPlugin.
type NullSchedulerPlugin struct {
	name  string
	param *share.Config
}

// Destroy реализует SchedulerPlugin.Destroy.
func (n *NullSchedulerPlugin) Destroy() error {
	return nil
}

// Execute реализует SchedulerPlugin.Execute.
func (n *NullSchedulerPlugin) Execute() {}

// Init реализует SchedulerPlugin.Init.
func (n *NullSchedulerPlugin) Init(reload bool) error {
	return nil
}

// Name реализует SchedulerPlugin.Name.
func (n *NullSchedulerPlugin) Name() string {
	return n.name
}

// NewNullSchedulerPlugin создает заглушку scheduler-плагина.
func NewNullSchedulerPlugin(name string, param *share.Config) SchedulerPlugin {
	return &NullSchedulerPlugin{
		name:  name,
		param: param,
	}
}
