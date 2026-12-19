package share

import (
	"sync"

	"go.uber.org/zap"
)

// Runtime — вызовы процесса, которые регистрирует ungate.
// Плагин видит только эти функции и не импортирует ungate.
type Runtime struct {
	Users         func(provider string) []string
	Send          func(user, provider, text string)
	SendAll       func(text string)
	SetMask       func(on bool)
	ReloadEssence func()
	DropProvider  func(contextName, providerName string) error
}

var (
	runtimeMu sync.RWMutex
	runtime   Runtime
)

// RegisterRuntime ставит обработчики процесса. Повтор заменяет предыдущие.
func RegisterRuntime(next Runtime) {
	runtimeMu.Lock()
	runtime = next
	runtimeMu.Unlock()
}

func currentRuntime() Runtime {
	runtimeMu.RLock()
	defer runtimeMu.RUnlock()
	return runtime
}

// WsUsers возвращает идентификаторы открытых соединений уведомлений.
// Пока обработчик не зарегистрирован, список пуст.
func WsUsers(provider string) []string {
	fn := currentRuntime().Users
	if fn == nil {
		return nil
	}
	return fn(provider)
}

// SendNotification шлёт текст соединениям пользователя и провайдера.
func SendNotification(user, provider, text string) {
	fn := currentRuntime().Send
	if fn == nil {
		zap.L().Error("notification send is not registered")
		return
	}
	fn(user, provider, text)
}

// SendNotificationAll шлёт текст всем открытым соединениям уведомлений.
func SendNotificationAll(text string) {
	fn := currentRuntime().SendAll
	if fn == nil {
		zap.L().Error("notification send all is not registered")
		return
	}
	fn(text)
}

// SetMask включает или снимает маску технических работ.
func SetMask(on bool) {
	fn := currentRuntime().SetMask
	if fn == nil {
		zap.L().Error("mask is not registered", zap.Bool("on", on))
		return
	}
	fn(on)
}

// ReloadEssence перечитывает снимки поднятых контекстов essence с кэшем.
func ReloadEssence() {
	fn := currentRuntime().ReloadEssence
	if fn == nil {
		zap.L().Error("essence reload is not registered")
		return
	}
	fn()
}

// DropProvider снимает поднятый экземпляр провайдера.
// Пока обработчик не зарегистрирован, вызов пишет отказ и возвращает nil.
func DropProvider(contextName, providerName string) error {
	fn := currentRuntime().DropProvider
	if fn == nil {
		zap.L().Error("provider drop is not registered", zap.String("context", contextName), zap.String("provider", providerName))
		return nil
	}
	return fn(contextName, providerName)
}
