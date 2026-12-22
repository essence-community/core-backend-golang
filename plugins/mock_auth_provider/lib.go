package main

import (
	"share"
	"share/error_gate"
	"share/plugin"
	"time"
)

var Plugin = plugin.NewNullInitAuthProviderPlugin("mock_auth", NewProviderPlugin)

type User struct {
	Id     string
	Login  string
	Action []string
	Pwd    string
	Data   map[string]any
}

type ProviderPlugin struct {
	plugin.AuthProviderPlugin
	name  string
	param *share.Config
	user  []User
}

// ProcessAuth implements plugin.AuthProviderPlugin.
func (p *ProviderPlugin) ProcessAuth(context *plugin.Context) (res *share.Session, err share.ProcessError) {
	plugin.DebugRequest(context, p.Name(), "ProcessAuth")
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

func NewProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	pl := ProviderPlugin{
		AuthProviderPlugin: plugin.NewNullAuthProviderPlugin(name, param),
		name:               name,
		param:              param,
		user:               make([]User, 0),
	}
	if users, ok := param.GetConfigArray("users"); ok {
		for _, val := range users {
			user := User{
				Data: make(map[string]any),
			}
			if login, ok := val.GetString("login"); ok {
				user.Login = login
				user.Pwd = login
				user.Id = login
			}
			if val, ok := val.GetString("password"); ok {
				user.Pwd = val
			}
			if val, ok := val.GetString("id"); ok {
				user.Id = val
			}
			if action, ok := val.GetStringArray("actions"); ok {
				user.Action = action
			}
			for k, v := range val.GetAllTree() {
				if k == "password" {
					continue
				}
				user.Data[k] = v
			}
			pl.user = append(pl.user, user)
		}
	}
	return &pl, nil
}
