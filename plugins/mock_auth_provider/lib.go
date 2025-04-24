package main

import (
	"fmt"
	"share"
	"share/error_gate"
	"share/plugin"
	"time"
)

type IPlugin struct{}

var Plugin = NewPluginInit()

// InitAuthProviderPlugin implements plugin.PluginInit.
func (p IPlugin) InitAuthProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	return NewProviderPlugin(name, param)
}

// InitContextPlugin implements plugin.PluginInit.
func (p IPlugin) InitContextPlugin(name string, param *share.Config) (plugin.ContextPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// InitDataPlugin implements plugin.PluginInit.
func (p IPlugin) InitDataPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// InitProviderPlugin implements plugin.PluginInit.
func (p IPlugin) InitProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// Name implements plugin.PluginInit.
func (p IPlugin) Name() string {
	return "mock_auth"
}

// PluginType implements plugin.PluginInit.
func (p IPlugin) PluginType() plugin.PluginType {
	return plugin.AuthProviderPluginType
}

func NewPluginInit() plugin.PluginInit {
	return IPlugin{}
}

type User struct {
	Id     string
	Login  string
	Action []string
	Pwd    string
	Data   map[string]any
}

type ProviderPlugin struct {
	name  string
	param *share.Config
	user  []User
}

// AfterSessionInit implements plugin.AuthProviderPlugin.
func (p *ProviderPlugin) AfterSessionInit(context *plugin.Context) error {
	return nil
}

// BeforeSessionInit implements plugin.AuthProviderPlugin.
func (p *ProviderPlugin) BeforeSessionInit(context *plugin.Context) error {
	return nil
}

// InitSessionStore implements plugin.AuthProviderPlugin.
func (p *ProviderPlugin) InitSessionStore(store plugin.SessionStore) error {
	return nil
}

// IsMinAnswer implements plugin.AuthProviderPlugin.
func (p *ProviderPlugin) IsMinAnswer() bool {
	return false
}

// ProcessAuth implements plugin.AuthProviderPlugin.
func (p *ProviderPlugin) ProcessAuth(context *plugin.Context) (res *share.Session, err share.ProcessError) {
	var user *User
	cvLogin, ok := (*context.Query.GetInput())["cv_login"]
	if !ok {
		err = error_gate.AUTH_UNAUTHORIZED
		return
	}
	cvPassword, ok := context.Params["cv_password"]
	if !ok {
		err = error_gate.AUTH_UNAUTHORIZED
		return
	}
	for _, val := range p.user {
		if val.Login == cvLogin && val.Pwd == cvPassword {
			user = &val
			break
		}
	}
	if user == nil {
		err = error_gate.AUTH_UNAUTHORIZED
		return
	}

	res, ok = context.SessionStore.CreateSession(user.Id, p.name, time.Hour, user.Data)
	if !ok {
		err = error_gate.AUTH_UNAUTHORIZED
		return
	}
	res.Action = user.Action
	return
}

// Destroy implements plugin.ProviderPlugin.
func (p *ProviderPlugin) Destroy() error {
	return nil
}

// Init implements plugin.ProviderPlugin.
func (p *ProviderPlugin) Init(reload bool) error {
	return nil
}

// InitContext implements plugin.ProviderPlugin.
func (p *ProviderPlugin) InitContext(context *plugin.Context) share.ProcessError {
	return nil
}

// Name implements plugin.ProviderPlugin.
func (p *ProviderPlugin) Name() string {
	return p.name
}

// ProcessSingle implements plugin.ProviderPlugin.
func (p *ProviderPlugin) ProcessSingle(context *plugin.Context) (*share.Result, share.ProcessError) {
	return nil, error_gate.UNSUPPORTED_METHOD
}

// ProcessStream implements plugin.ProviderPlugin.
func (p *ProviderPlugin) ProcessStream(context *plugin.Context) (*share.Result, share.ProcessError) {
	return nil, error_gate.UNSUPPORTED_METHOD
}

func NewProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	pl := ProviderPlugin{
		name:  name,
		param: param,
		user:  make([]User, 0),
	}
	if users, ok := param.GetConfigArray("users"); ok {
		for _, val := range users {
			user := User{
				Data: make(map[string]any),
			}
			if login, ok := val.GetString("cv_login"); ok {
				user.Login = login
				user.Pwd = login
				user.Id = login
			}
			if val, ok := val.GetString("cv_password"); ok {
				user.Pwd = val
			}
			if val, ok := val.GetString("ck_id"); ok {
				user.Id = val
			}
			if action, ok := val.GetStringArray("ca_actions"); ok {
				user.Action = action
			}
			for k, v := range val.GetAllTree() {
				if k == "cv_password" {
					continue
				}
				user.Data[k] = v
			}
			pl.user = append(pl.user, user)
		}
	}
	return &pl, nil
}
