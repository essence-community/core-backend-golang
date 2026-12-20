package http

import (
	"share"
	"ungate/cluster"
	"ungate/http/ctrl"
	"ungate/http/notify"
	uplugin "ungate/plugin"
)

type userLister interface {
	ListUsers() []map[string]any
}

type sessionLister interface {
	ListSessions() []map[string]any
}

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
		ContextUsers:  contextUsers,
		ContextSessions: contextSessions,
		Broadcast:     cluster.Broadcast,
		PluginClasses: mgr.ClassNames,
		PluginParams: func(kind, name string) any {
			return mgr.ClassParams(kind, name)
		},
		ReloadContext:        mgr.ReloadContext,
		DropContextProviders: mgr.DropContextProviders,
	})
}

func contextUsers(contextName string) []map[string]any {
	store := ctrl.StoreByContext(contextName)
	if store == nil {
		return nil
	}
	if listed, ok := store.(userLister); ok {
		return listed.ListUsers()
	}
	return nil
}

func contextSessions() []map[string]any {
	out := make([]map[string]any, 0)
	for _, store := range ctrl.SessionStores() {
		listed, ok := store.SessionStore.(sessionLister)
		if !ok {
			continue
		}
		out = append(out, listed.ListSessions()...)
	}
	return out
}
