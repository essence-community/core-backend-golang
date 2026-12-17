package pg

import (
	"share"
	"share/db"
	"share/plugin"
)

type ContextCachePlugin struct {
	*ContextOnlinePlugin
}

// Destroy implements plugin.ContextPlugin.
func (c *ContextCachePlugin) Destroy() error {
	return nil
}

// HandleResult implements plugin.ContextPlugin.
func (c *ContextCachePlugin) HandleResult(res *share.Result) (*share.Result, share.ProcessError) {
	return nil, nil
}

// Init implements plugin.ContextPlugin.
func (c *ContextCachePlugin) Init(reload bool) error {
	return nil
}

// InitContext implements plugin.ContextPlugin.
func (c *ContextCachePlugin) InitContext(context *plugin.Context) (*share.Result, share.ProcessError) {
	res := share.NewSingleResultWithData("")

	return res, nil
}

// Name implements plugin.ContextPlugin.
func (c *ContextCachePlugin) Name() string {
	return c.name
}

func NewCacheContextPlugin(name string, param *share.Config, dataSource db.DataSource) (plugin.ContextPlugin, error) {
	contextPlugin := &ContextCachePlugin{
		ContextOnlinePlugin: &ContextOnlinePlugin{
			name:       name,
			param:      param,
			dataSource: dataSource,
			isCache:    true,
		},
	}
	return contextPlugin, nil
}
