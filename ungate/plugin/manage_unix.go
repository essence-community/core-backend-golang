//go:build !windows

package plugin

import (
	"fmt"
	"os"
	"plugin"
	"share"
	splugin "share/plugin"
	"strings"
)

func (c *PluginManager) Init() error {
	c.Lock()
	defer c.Unlock()
	conf := share.GetConfig()
	dir, ok := conf.GetString("plugin.dir")
	if !ok {
		return fmt.Errorf("plugin.dir not set")
	}
	// Load all plugins
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".so") {
			// Load the plugin
			p, err := plugin.Open(dir + "/" + file.Name())
			if err != nil {
				continue
			}
			v, err := p.Lookup("Plugin")
			if err != nil {
				continue
			}
			var plugin splugin.PluginInit
			pl, ok := v.(*splugin.PluginInit)
			if !ok {
				pl, ok := v.(splugin.PluginInit)
				if !ok {
					continue
				} else {
					plugin = pl
				}
			} else {
				plugin = *pl
			}

			switch plugin.PluginType() {
			case splugin.DataPluginType:
				c.dataPlugins[plugin.Name()] = plugin
			case splugin.ContextPluginType:
				c.contextPlugins[plugin.Name()] = plugin
			case splugin.ProviderPluginType:
				c.providerPlugins[plugin.Name()] = plugin
			case splugin.AuthProviderPluginType:
				c.authProviderPlugins[plugin.Name()] = plugin
			default:
				return fmt.Errorf("unknown plugin type %d name %s", plugin.PluginType(), plugin.Name())
			}
		}
	}

	return nil
}
