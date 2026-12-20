//go:build !windows

package plugin

import (
	"fmt"
	"os"
	"plugin"
	"share"
	splugin "share/plugin"
	"strings"

	"go.uber.org/zap"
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
				zap.L().Warn("Error open plugin", zap.String("name", file.Name()), zap.Error(err))
				continue
			}
			v, err := p.Lookup("Plugin")
			if err != nil {
				zap.L().Warn("Error open plugin", zap.String("name", file.Name()), zap.Error(err))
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

			if err := c.register(plugin); err != nil {
				return err
			}
		}
	}

	return nil
}
