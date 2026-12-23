package plugin

import (
	"fmt"
	"share"
	splugin "share/plugin"
	"share/utils"
	"strings"
	"sync"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

type PluginProvider struct {
	splugin.PluginType
	splugin.AuthProviderPlugin
	splugin.ProviderPlugin
}

type PluginManager struct {
	sync.Mutex
	sync.Once
	dataPlugins           map[string]splugin.PluginInit
	contextPlugins        map[string]splugin.PluginInit
	providerPlugins       map[string]splugin.PluginInit
	authProviderPlugins   map[string]splugin.PluginInit
	eventPlugins          map[string]splugin.PluginInit
	schedulerPlugins      map[string]splugin.PluginInit
	initedEvents          []splugin.EventPlugin
	initedSchedulers      []splugin.SchedulerPlugin
	schedCron             *cron.Cron
	schedIDs              []cron.EntryID
	initedDataPlugins     map[string]splugin.DataPlugin
	initedContextPlugins  map[string]splugin.ContextPlugin
	initedProviderPlugins map[string]*PluginProvider
}

func NewPluginManager() PluginManager {
	return PluginManager{
		dataPlugins:           make(map[string]splugin.PluginInit),
		contextPlugins:        make(map[string]splugin.PluginInit),
		providerPlugins:       make(map[string]splugin.PluginInit),
		authProviderPlugins:   make(map[string]splugin.PluginInit),
		eventPlugins:          make(map[string]splugin.PluginInit),
		schedulerPlugins:      make(map[string]splugin.PluginInit),
		initedDataPlugins:     make(map[string]splugin.DataPlugin),
		initedContextPlugins:  make(map[string]splugin.ContextPlugin),
		initedProviderPlugins: make(map[string]*PluginProvider),
	}
}

// pluginParam возвращает parameter плагина или пустой конфиг, если блока нет.
func pluginParam(conf *share.Config) *share.Config {
	param, ok := conf.GetConfig("parameter")
	if !ok || param == nil {
		return share.NewConfig()
	}
	return param
}

// register кладёт загруженный плагин в карту своего типа.
// Вызывается под Lock из Init. Неизвестный тип — ошибка.
func (c *PluginManager) register(p splugin.PluginInit) error {
	switch p.PluginType() {
	case splugin.DataPluginType:
		c.dataPlugins[p.Name()] = p
	case splugin.ContextPluginType:
		c.contextPlugins[p.Name()] = p
	case splugin.ProviderPluginType:
		c.providerPlugins[p.Name()] = p
	case splugin.AuthProviderPluginType:
		c.authProviderPlugins[p.Name()] = p
	case splugin.EventPluginType:
		c.eventPlugins[p.Name()] = p
	case splugin.SchedulerPluginType:
		c.schedulerPlugins[p.Name()] = p
	default:
		return fmt.Errorf("unknown plugin type %d name %s", p.PluginType(), p.Name())
	}
	return nil
}

var globalPluginManager = NewPluginManager()

func GetPluginManager() *PluginManager {
	globalPluginManager.Lock()
	defer globalPluginManager.Unlock()
	return &globalPluginManager
}

// ClassNames возвращает имена загруженных классов указанного типа.
func (c *PluginManager) ClassNames(kind string) []string {
	c.Lock()
	defer c.Unlock()
	var src map[string]splugin.PluginInit
	switch kind {
	case "provider":
		src = c.providerPlugins
	case "auth":
		names := make([]string, 0, len(c.providerPlugins)+len(c.authProviderPlugins))
		for name := range c.providerPlugins {
			names = append(names, name)
		}
		for name := range c.authProviderPlugins {
			names = append(names, name)
		}
		return names
	case "context":
		src = c.contextPlugins
	case "data":
		src = c.dataPlugins
	case "event":
		src = c.eventPlugins
	case "scheduler":
		src = c.schedulerPlugins
	default:
		return nil
	}
	names := make([]string, 0, len(src))
	for name := range src {
		names = append(names, name)
	}
	return names
}

// ClassParams возвращает описание параметров загруженного класса.
func (c *PluginManager) ClassParams(kind, name string) splugin.ParamsInfo {
	c.Lock()
	defer c.Unlock()
	var src map[string]splugin.PluginInit
	var fallback splugin.PluginType
	switch kind {
	case "provider":
		if p, ok := c.authProviderPlugins[name]; ok {
			return p.ParamsInfo()
		}
		src = c.providerPlugins
		fallback = splugin.ProviderPluginType
	case "context":
		src = c.contextPlugins
		fallback = splugin.ContextPluginType
	case "data":
		src = c.dataPlugins
		fallback = splugin.DataPluginType
	case "event":
		src = c.eventPlugins
		fallback = splugin.EventPluginType
	case "scheduler":
		src = c.schedulerPlugins
		fallback = splugin.SchedulerPluginType
	default:
		return nil
	}
	if p, ok := src[name]; ok {
		return p.ParamsInfo()
	}
	return splugin.BaseParams(fallback)
}

func (c *PluginManager) GetContextPlugin(name string) (splugin.ContextPlugin, error) {
	c.Lock()
	defer c.Unlock()
	if plugin, ok := c.initedContextPlugins[name]; ok {
		return plugin, nil
	}
	if arr, ok := share.GetConfig().GetConfigArray("plugin.context"); ok {
		for _, conf := range arr {
			if nameKey, ok := conf.GetString("name"); ok && strings.Compare(name, nameKey) == 0 {
				if disable, ok := conf.GetBool("disable"); ok && disable {
					continue
				}
				if namePlugin, ok := conf.GetString("plugin"); ok {
					if plugin, ok := c.contextPlugins[namePlugin]; ok {
						param := pluginParam(conf)
						p, err := plugin.InitContextPlugin(name, param)
						if err != nil {
							return nil, err
						}
						if err = p.Init(false); err != nil {
							return nil, err
						}
						zap.L().Info("Loaded context plugin", zap.String("name", name))
						c.initedContextPlugins[name] = p
						return p, nil
					}
				}
			}
		}
	}
	return nil, fmt.Errorf("context plugin %s not found", name)
}

func (c *PluginManager) GetDataPlugin(name string, contextName string, providerName string) (splugin.DataPlugin, error) {
	c.Lock()
	defer c.Unlock()
	saveName := contextName + "_" + providerName + "_" + name
	if plugin, ok := c.initedDataPlugins[saveName]; ok {
		return plugin, nil
	}
	if arr, ok := share.GetConfig().GetConfigArray("plugin.data"); ok {
		for _, conf := range arr {
			if nameKey, ok := conf.GetString("name"); ok && strings.Compare(name, nameKey) == 0 {
				if disable, ok := conf.GetBool("disable"); ok && disable {
					continue
				}
				if providerKey, ok := conf.GetString("provider"); ok && !utils.EqualsIgnoreCase(providerKey, "all") && strings.Compare(providerKey, providerName) != 0 {
					continue
				}
				if contextKey, ok := conf.GetString("context"); ok && !utils.EqualsIgnoreCase(contextKey, "all") && strings.Compare(contextKey, contextKey) != 0 {
					continue
				}
				if namePlugin, ok := conf.GetString("plugin"); ok {
					if plugin, ok := c.dataPlugins[namePlugin]; ok {
						param := pluginParam(conf)
						p, err := plugin.InitDataPlugin(name, param)
						if err != nil {
							return nil, err
						}
						if err = p.Init(false); err != nil {
							return nil, err
						}
						zap.L().Info("Loaded data plugin", zap.String("name", name))
						c.initedDataPlugins[saveName] = p
						return p, nil

					}
				}
			}
		}
	}
	return nil, fmt.Errorf("data plugin %s not found", name)
}

func (c *PluginManager) GetProviderPlugin(name string, contextName string) (*PluginProvider, error) {
	c.Lock()
	defer c.Unlock()
	saveName := contextName + "_" + name
	if plugin, ok := c.initedProviderPlugins[saveName]; ok {
		return plugin, nil
	}
	if arr, ok := share.GetConfig().GetConfigArray("plugin.provider"); ok {
		for _, conf := range arr {
			if nameKey, ok := conf.GetString("name"); ok && strings.Compare(name, nameKey) == 0 {
				if disable, ok := conf.GetBool("disable"); ok && disable {
					continue
				}
				if contextKey, ok := conf.GetString("context"); ok && !utils.EqualsIgnoreCase(contextKey, "all") && strings.Compare(contextKey, contextKey) != 0 {
					continue
				}
				if namePlugin, ok := conf.GetString("plugin"); ok {
					if plugin, ok := c.providerPlugins[namePlugin]; ok {
						param := pluginParam(conf)
						p, err := plugin.InitProviderPlugin(name, param)
						if err != nil {
							return nil, err
						}
						if err = p.Init(false); err != nil {
							return nil, err
						}
						zap.L().Info("Loaded provider plugin", zap.String("name", name))
						pl := PluginProvider{
							PluginType:     splugin.ProviderPluginType,
							ProviderPlugin: p,
						}
						c.initedProviderPlugins[saveName] = &pl
						return &pl, nil
					}
					if plugin, ok := c.authProviderPlugins[namePlugin]; ok {
						param := pluginParam(conf)
						p, err := plugin.InitAuthProviderPlugin(name, param)
						if err != nil {
							return nil, err
						}
						if err = p.Init(false); err != nil {
							return nil, err
						}
						zap.L().Info("Loaded auth provider plugin", zap.String("name", name))
						pl := PluginProvider{
							PluginType:         splugin.AuthProviderPluginType,
							AuthProviderPlugin: p,
						}
						c.initedProviderPlugins[saveName] = &pl
						return &pl, nil
					}
				}
			}
		}
	}
	return nil, fmt.Errorf("provider plugin %s not found", name)
}

// DropProvider уничтожает поднятый провайдер и убирает его ключ.
// Нет экземпляра — выход без ошибки.
func (c *PluginManager) DropProvider(contextName, providerName string) error {
	c.Lock()
	key := contextName + "_" + providerName
	pl, ok := c.initedProviderPlugins[key]
	if !ok {
		c.Unlock()
		return nil
	}
	delete(c.initedProviderPlugins, key)
	c.Unlock()
	if pl.ProviderPlugin != nil {
		return pl.ProviderPlugin.Destroy()
	}
	if pl.AuthProviderPlugin != nil {
		return pl.AuthProviderPlugin.Destroy()
	}
	return nil
}

// DropContextProviders снимает поднятые провайдеры контекста.
// Пустое имя снимает провайдеры всех контекстов. Нет экземпляра — без ошибки.
func (c *PluginManager) DropContextProviders(contextName string) error {
	c.Lock()
	var drop []*PluginProvider
	for key, pl := range c.initedProviderPlugins {
		if contextName == "" || strings.HasPrefix(key, contextName+"_") {
			drop = append(drop, pl)
			delete(c.initedProviderPlugins, key)
		}
	}
	c.Unlock()
	var first error
	for _, pl := range drop {
		var err error
		if pl.ProviderPlugin != nil {
			err = pl.ProviderPlugin.Destroy()
		} else if pl.AuthProviderPlugin != nil {
			err = pl.AuthProviderPlugin.Destroy()
		}
		if err != nil && first == nil {
			first = err
		}
	}
	return first
}

// ReloadContext вызывает Init(true) у уже поднятого контекста.
// Нет экземпляра — без ошибки.
func (c *PluginManager) ReloadContext(name string) error {
	c.Lock()
	p, ok := c.initedContextPlugins[name]
	c.Unlock()
	if !ok {
		return nil
	}
	return p.Init(true)
}

// ReloadAllContexts вызывает Init(true) у каждого уже поднятого контекста.
func (c *PluginManager) ReloadAllContexts() error {
	c.Lock()
	list := make([]splugin.ContextPlugin, 0, len(c.initedContextPlugins))
	for _, p := range c.initedContextPlugins {
		list = append(list, p)
	}
	c.Unlock()
	var first error
	for _, p := range list {
		if err := p.Init(true); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// ReloadEssenceCaches вызывает Init(true) у уже поднятых контекстов essence с кэшем.
func (c *PluginManager) ReloadEssenceCaches() {
	cached := map[string]bool{}
	if arr, ok := share.GetConfig().GetConfigArray("plugin.context"); ok {
		for _, conf := range arr {
			name, ok := conf.GetString("name")
			if !ok {
				continue
			}
			pluginName, _ := conf.GetString("plugin")
			param := pluginParam(conf)
			on, _ := param.GetBool("enableCache")
			if pluginName == "essence" && on {
				cached[name] = true
			}
		}
	}
	c.Lock()
	var list []splugin.ContextPlugin
	for name, p := range c.initedContextPlugins {
		if cached[name] {
			list = append(list, p)
		}
	}
	c.Unlock()
	for _, p := range list {
		if err := p.Init(true); err != nil {
			zap.L().Error("reload essence cache", zap.String("name", p.Name()), zap.Error(err))
		}
	}
}

func (c *PluginManager) IsAuthProviderPlugin(namePlugin string) bool {
	if _, ok := c.authProviderPlugins[namePlugin]; ok {
		return true
	}
	return false
}

// StartRuntime поднимает plugin.event и plugin.scheduler после загрузки каталога.
// Ошибка одной записи пишется в лог и не останавливает остальные.
func (c *PluginManager) StartRuntime() error {
	c.Lock()
	defer c.Unlock()
	c.startEvents()
	c.startSchedulers()
	if c.schedCron != nil {
		c.schedCron.Start()
	}
	return nil
}

// StopRuntime вызывает Destroy у запущенных event и scheduler.
func (c *PluginManager) StopRuntime() {
	c.Lock()
	defer c.Unlock()
	if c.schedCron != nil {
		<-c.schedCron.Stop().Done()
		for _, id := range c.schedIDs {
			c.schedCron.Remove(id)
		}
		c.schedIDs = nil
	}
	for _, p := range c.initedSchedulers {
		if err := p.Destroy(); err != nil {
			zap.L().Error("destroy scheduler plugin", zap.String("name", p.Name()), zap.Error(err))
		}
	}
	c.initedSchedulers = nil
	for _, p := range c.initedEvents {
		if err := p.Destroy(); err != nil {
			zap.L().Error("destroy event plugin", zap.String("name", p.Name()), zap.Error(err))
		}
	}
	c.initedEvents = nil
}

func (c *PluginManager) startEvents() {
	eachEnabled("plugin.event", func(name, pluginName string, conf *share.Config) {
		pl, ok := c.eventPlugins[pluginName]
		if !ok {
			zap.L().Error("event plugin not found", zap.String("name", name), zap.String("plugin", pluginName))
			return
		}
		param := pluginParam(conf)
		p, err := pl.InitEventPlugin(name, param)
		if err != nil {
			zap.L().Error("init event plugin", zap.String("name", name), zap.Error(err))
			return
		}
		if err = p.Init(false); err != nil {
			zap.L().Error("init event plugin", zap.String("name", name), zap.Error(err))
			return
		}
		c.initedEvents = append(c.initedEvents, p)
	})
}

func (c *PluginManager) startSchedulers() {
	eachEnabled("plugin.scheduler", func(name, pluginName string, conf *share.Config) {
		pl, ok := c.schedulerPlugins[pluginName]
		if !ok {
			zap.L().Error("scheduler plugin not found", zap.String("name", name), zap.String("plugin", pluginName))
			return
		}
		param := pluginParam(conf)
		p, err := pl.InitSchedulerPlugin(name, param)
		if err != nil {
			zap.L().Error("init scheduler plugin", zap.String("name", name), zap.Error(err))
			return
		}
		if err = p.Init(false); err != nil {
			zap.L().Error("init scheduler plugin", zap.String("name", name), zap.Error(err))
			return
		}
		c.initedSchedulers = append(c.initedSchedulers, p)
		if err = c.schedule(conf, p); err != nil {
			zap.L().Error("scheduler cron", zap.String("name", name), zap.Error(err))
		}
	})
}

func (c *PluginManager) schedule(conf *share.Config, p splugin.SchedulerPlugin) error {
	enable, ok := conf.GetBool("enable")
	if !ok || !enable {
		return nil
	}
	spec, _ := conf.GetString("cron")
	if spec == "" {
		return nil
	}
	if c.schedCron == nil {
		c.schedCron = cron.New(cron.WithParser(cron.NewParser(
			cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow,
		)))
	}
	lock, err := parseShedLock(p.Name(), conf)
	if err != nil {
		return err
	}
	if lock != nil {
		if err = lock.open(); err != nil {
			return err
		}
	}
	job := p.Execute
	if lock != nil {
		job = func() { lock.run(p.Execute) }
	}
	var id cron.EntryID
	id, err = c.schedCron.AddFunc(spec, job)
	if err != nil {
		return err
	}
	c.schedIDs = append(c.schedIDs, id)
	return nil
}

func eachEnabled(key string, fn func(name, pluginName string, conf *share.Config)) {
	arr, ok := share.GetConfig().GetConfigArray(key)
	if !ok {
		return
	}
	for _, conf := range arr {
		if disable, ok := conf.GetBool("disable"); ok && disable {
			continue
		}
		name, ok := conf.GetString("name")
		if !ok {
			continue
		}
		pluginName, ok := conf.GetString("plugin")
		if !ok {
			continue
		}
		fn(name, pluginName, conf)
	}
}
