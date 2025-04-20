package ctrl

import (
	"fmt"
	"share"
	"share/error_gate"
	"share/plugin"
	"share/utils"
	"slices"
	uplugin "ungate/plugin"
)

func getDataPlugin(context *plugin.Context, rctx *RouterContext) (res []plugin.DataPlugin, err error) {
	pls := make([]DataPlugin, 0)
	for _, pl := range rctx.DataPlugin {
		if !utils.EqualsIgnoreCase(pl.Provider, context.ProviderName) &&
			!utils.EqualsIgnoreCase(pl.Provider, "all") {
			continue
		}
		if pl.Require || slices.Contains(context.PluginName, pl.Name) {
			pls = append(pls, pl)
		}
	}
	if len(pls) == 0 {
		for _, pl := range rctx.DataPlugin {
			if !utils.EqualsIgnoreCase(pl.Provider, context.ProviderName) &&
				!utils.EqualsIgnoreCase(pl.Provider, "all") {
				continue
			}
			if pl.Default {
				pls = append(pls, pl)
			}
		}
	}
	var pl plugin.DataPlugin
	res = make([]plugin.DataPlugin, 0)
	for _, info := range pls {
		pl, err = uplugin.GetPluginManager().GetDataPlugin(info.Name, context.ContextPlugin.Name(), context.ProviderName)
		if err != nil {
			return
		}
		res = append(res, pl)
	}

	return
}

func HandleProvider(context *plugin.Context, rctx *RouterContext) (res *share.Result, err error) {
	var pls []plugin.DataPlugin
	var pl *uplugin.PluginProvider
	pl, err = uplugin.GetPluginManager().GetProviderPlugin(context.ProviderName, context.ContextPlugin.Name())
	if err != nil {
		return
	}
	if pl.PluginType == plugin.AuthProviderPluginType {
		return HandleAuthProvider(context, rctx, pl.AuthProviderPlugin)
	}
	pls, err = getDataPlugin(context, rctx)
	if err != nil {
		return
	}
	ppl := pl.ProviderPlugin
	for _, dpl := range pls {
		err = dpl.BeforeInitQueryPerform(context)
		if err != nil {
			break
		}
	}
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	err = ppl.InitContext(context)
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	for _, dpl := range pls {
		err = dpl.AfterInitQueryPerform(context)
		if err != nil {
			break
		}
	}
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	if conn := context.Query.GetConnection(); conn != nil {
		err = (*conn).StartTx()
	}
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	for _, dpl := range pls {
		res, err = dpl.BeforeQueryExecutePerform(context)
		if err != nil || res != nil {
			break
		}
	}
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	if res == nil {
		if context.Action == plugin.AuthAction {
			err = fmt.Errorf("%v", "Not implemented")
			return
		}
		if context.Action == plugin.SingleAction {
			res, err = ppl.ProcessSingle(context)
		} else if context.Action == plugin.UploadAction {
			res, err = ppl.ProcessSingle(context)
		} else {
			res, err = ppl.ProcessStream(context)
		}
	}
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	for _, dpl := range pls {
		var r *share.Result
		r, err = dpl.AfterQueryExecutePerform(context, res)
		if err != nil {
			break
		}
		if r != nil {
			res = r
		}
	}
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	return
}

func HandleAuthProvider(context *plugin.Context, rctx *RouterContext, pl plugin.AuthProviderPlugin) (res *share.Result, err error) {
	var sess *share.Session
	var pls []plugin.DataPlugin
	pls, err = getDataPlugin(context, rctx)
	if err != nil {
		return
	}
	for _, dpl := range pls {
		err = dpl.BeforeInitQueryPerform(context)
		if err != nil {
			break
		}
	}
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	err = pl.InitContext(context)
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	for _, dpl := range pls {
		err = dpl.AfterInitQueryPerform(context)
		if err != nil {
			break
		}
	}
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}

	if conn := context.Query.GetConnection(); conn != nil {
		err = (*conn).StartTx()
	}
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	if context.Action == plugin.AuthAction {
		for _, dpl := range pls {
			var s *share.Session
			s, err = dpl.BeforeSession(context)
			if err != nil {
				break
			}
			if s != nil {
				sess = s
				break
			}
		}

		if sess == nil {
			sess, err = pl.ProcessAuth(context)
		}
		if err != nil {
			for _, dpl := range pls {
				res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
				if err != nil {
					break
				}
			}
			return
		}
		if sess == nil {
			err = error_gate.AUTH_UNAUTHORIZED
			return
		}
		context.Session = sess
		r := share.NewResult()
		res = &r
		go func() {
			r.Result <- sess.Answer(pl.IsMinAnswer(), rctx.SessionStore.SecretParam)
			close(r.Result)
		}()
		return
	}
	if context.Query.IsNeedSession() && context.Session == nil {
		err = error_gate.REQUIRED_AUTH
		return
	}
	for _, dpl := range pls {
		res, err = dpl.BeforeQueryExecutePerform(context)
		if err != nil || res != nil {
			break
		}
	}
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	if res == nil {
		switch context.Action {
		case plugin.SingleAction:
			res, err = pl.ProcessSingle(context)
		case plugin.UploadAction:
			res, err = pl.ProcessSingle(context)
		default:
			res, err = pl.ProcessStream(context)
		}
	}
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	for _, dpl := range pls {
		var r *share.Result
		r, err = dpl.AfterQueryExecutePerform(context, res)
		if err != nil {
			break
		}
		if r != nil {
			res = r
		}
	}
	if err != nil {
		for _, dpl := range pls {
			res, err = dpl.HandleError(context, share.NewProcessError(500, err.Error()))
			if err != nil {
				break
			}
		}
		return
	}
	return
}
