package ctrl

import (
	"fmt"
	"share"
	"share/error_gate"
	"share/plugin"
	"share/utils"
	"slices"
	uplugin "ungate/plugin"

	"go.uber.org/zap"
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
	context.Logger = share.LoggerWithLevel(context.Logger, providerLoggerLevel(context.ProviderName)).With(zap.String("provider_plugin", ppl.Name()))
	for _, dpl := range pls {
		context.Logger.Log(share.TraceLevel, "Run BeforeInitQueryPerform", zap.String("data_plugin", dpl.Name()))
		err = dpl.BeforeInitQueryPerform(context)
		if err != nil {
			break
		}
	}
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	context.Logger.Log(share.TraceLevel, "Run InitContext provider")
	err = ppl.InitContext(context)
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	for _, dpl := range pls {
		context.Logger.Log(share.TraceLevel, "Run AfterInitQueryPerform", zap.String("data_plugin", dpl.Name()))
		err = dpl.AfterInitQueryPerform(context)
		if err != nil {
			break
		}
	}
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	if context.Query.IsNeedSession() && context.Session == nil {
		err = error_gate.REQUIRED_AUTH
		return
	}
	if conn := context.Query.GetConnection(); conn != nil &&
		(context.Action == plugin.SingleAction || context.Action == plugin.UploadAction) {
		err = (*conn).StartTx()
	}
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	for _, dpl := range pls {
		context.Logger.Log(share.TraceLevel, "Run BeforeQueryExecutePerform", zap.String("data_plugin", dpl.Name()))
		res, err = dpl.BeforeQueryExecutePerform(context)
		if err != nil || res != nil {
			break
		}
	}
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	if res == nil {
		switch context.Action {
		case plugin.AuthAction:
			err = fmt.Errorf("%v", "Not implemented")
			return
		case plugin.SingleAction:
			context.Logger.Log(share.TraceLevel, "Run ProcessSingle")
			res, err = ppl.ProcessSingle(context)
		case plugin.UploadAction:
			context.Logger.Log(share.TraceLevel, "Run ProcessSingle")
			res, err = ppl.ProcessSingle(context)
		default:
			context.Logger.Log(share.TraceLevel, "Run ProcessStream")
			res, err = ppl.ProcessStream(context)
		}
	}
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	for _, dpl := range pls {
		var r *share.Result
		context.Logger.Log(share.TraceLevel, "Run AfterQueryExecutePerform", zap.String("data_plugin", dpl.Name()))
		r, err = dpl.AfterQueryExecutePerform(context, res)
		if err != nil {
			break
		}
		if r != nil {
			res = r
		}
	}
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	return
}

func HandleError(pls []plugin.DataPlugin, context *plugin.Context, inerr error) (res *share.Result, err error) {
	var e share.ProcessError
	if err, ok := inerr.(share.ProcessError); ok {
		e = err
	} else {
		e = share.NewProcessError(500, inerr.Error())
	}
	context.Logger.Debug("HandleError", zap.Error(e))
	for _, dpl := range pls {
		context.Logger.Log(share.TraceLevel, "Run HandleError", zap.String("data_plugin", dpl.Name()))
		res, err = dpl.HandleError(context, e)
		if err != nil {
			break
		}
		if res != nil {
			break
		}
	}
	err = e
	return
}

func HandleAuthProvider(context *plugin.Context, rctx *RouterContext, pl plugin.AuthProviderPlugin) (res *share.Result, err error) {
	var sess *share.Session
	var pls []plugin.DataPlugin
	context.Logger = share.LoggerWithLevel(context.Logger, providerLoggerLevel(context.ProviderName)).With(zap.String("provider_plugin", pl.Name()))
	pls, err = getDataPlugin(context, rctx)
	if err != nil {
		return
	}
	for _, dpl := range pls {
		context.Logger.Log(share.TraceLevel, "Run BeforeInitQueryPerform", zap.String("data_plugin", dpl.Name()))
		err = dpl.BeforeInitQueryPerform(context)
		if err != nil {
			break
		}
	}
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	context.Logger.Log(share.TraceLevel, "Run InitContext provider")
	err = pl.InitContext(context)
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	for _, dpl := range pls {
		context.Logger.Log(share.TraceLevel, "Run AfterInitQueryPerform", zap.String("data_plugin", dpl.Name()))
		err = dpl.AfterInitQueryPerform(context)
		if err != nil {
			break
		}
	}
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	if context.Query.IsNeedSession() && context.Session == nil && context.Action != plugin.AuthAction {
		err = error_gate.REQUIRED_AUTH
		return
	}
	if conn := context.Query.GetConnection(); conn != nil {
		err = (*conn).StartTx()
	}
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	if context.Action == plugin.AuthAction {
		for _, dpl := range pls {
			var s *share.Session
			context.Logger.Log(share.TraceLevel, "Run BeforeSession", zap.String("data_plugin", dpl.Name()))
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
			context.Logger.Log(share.TraceLevel, "Run ProcessAuth")
			sess, err = pl.ProcessAuth(context)
		}
		if err != nil {
			res, err = HandleError(pls, context, err)
			return
		}
		if sess == nil {
			err = error_gate.AUTH_UNAUTHORIZED
			return
		}
		context.Session = sess
		res = share.NewSingleResultWithData(sess.Answer(pl.IsMinAnswer(), rctx.SessionStore.SecretParam))
		return
	}
	for _, dpl := range pls {
		context.Logger.Log(share.TraceLevel, "Run BeforeQueryExecutePerform", zap.String("data_plugin", dpl.Name()))
		res, err = dpl.BeforeQueryExecutePerform(context)
		if err != nil || res != nil {
			break
		}
	}
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	if res == nil {
		switch context.Action {
		case plugin.SingleAction:
			context.Logger.Log(share.TraceLevel, "Run ProcessSingle")
			res, err = pl.ProcessSingle(context)
		case plugin.UploadAction:
			context.Logger.Log(share.TraceLevel, "Run ProcessSingle")
			res, err = pl.ProcessSingle(context)
		default:
			context.Logger.Log(share.TraceLevel, "Run ProcessStream")
			res, err = pl.ProcessStream(context)
		}
	}
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	for _, dpl := range pls {
		var r *share.Result
		context.Logger.Log(share.TraceLevel, "Run AfterQueryExecutePerform", zap.String("data_plugin", dpl.Name()))
		r, err = dpl.AfterQueryExecutePerform(context, res)
		if err != nil {
			break
		}
		if r != nil {
			res = r
		}
	}
	if err != nil {
		res, err = HandleError(pls, context, err)
		return
	}
	return
}
