package http

import (
	"share"
	"ungate/http/notify"
	uplugin "ungate/plugin"
)

// RegisterProcessRuntime связывает вызовы плагинов с уведомлениями, кэшем essence и провайдерами.
func RegisterProcessRuntime() {
	mgr := uplugin.GetPluginManager()
	share.RegisterRuntime(share.Runtime{
		Users:         notify.Default.Users,
		Send:          notify.Default.Send,
		SendAll:       notify.Default.SendAll,
		SetMask:       notify.Default.SetMask,
		ReloadEssence: mgr.ReloadEssenceCaches,
		DropProvider:  mgr.DropProvider,
	})
}
