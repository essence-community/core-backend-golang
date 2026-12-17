package plugin

import (
	"fmt"
	"share"
	splugin "share/plugin"
	"share/utils"
	"strings"
	"sync"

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
		initedDataPlugins:     make(map[string]splugin.DataPlugin),
		initedContextPlugins:  make(map[string]splugin.ContextPlugin),
		initedProviderPlugins: make(map[string]*PluginProvider),
	}
}

var globalPluginManager = NewPluginManager()

func GetPluginManager() *PluginManager {
	globalPluginManager.Lock()
	defer globalPluginManager.Unlock()
	return &globalPluginManager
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
						param, _ := conf.GetConfig("parameter")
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
						param, _ := conf.GetConfig("parameter")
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
						param, _ := conf.GetConfig("parameter")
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
						param, _ := conf.GetConfig("parameter")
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

func (c *PluginManager) IsAuthProviderPlugin(namePlugin string) bool {
	if _, ok := c.authProviderPlugins[namePlugin]; ok {
		return true
	}
	return false
}
