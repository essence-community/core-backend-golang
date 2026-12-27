package ctrl

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"share"
	"share/error_gate"
	"share/plugin"
	"share/utils"
	"sort"
	"strings"
	"time"
	"ungate/http/session"
	uplugin "ungate/plugin"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SessionStore struct {
	plugin.SessionStore
	Context      string
	SecretCookie []byte
	SecretParam  []byte
	CookieName   string
	Cookie       *http.Cookie
}

var DURATION = time.Minute * 15

// sessionStores — хранилища контекстов маршрута. Хаб уведомлений ищет в них сессию WebSocket.
var sessionStores []SessionStore

// SessionStores возвращает хранилища, собранные при загрузке маршрутов.
func SessionStores() []SessionStore {
	return sessionStores
}

// StoreByContext возвращает хранилище контекста. Нет контекста — nil.
func StoreByContext(context string) plugin.SessionStore {
	for _, store := range sessionStores {
		if store.Context == context {
			return store.SessionStore
		}
	}
	return nil
}

func (s *SessionStore) CheckSession(context *plugin.Context) {
	if context.Session == nil {
		return
	}

	if time.Now().Add(DURATION).After(context.Session.Expire) {
		context.Session.Expire = time.Now().Add(context.Session.Duration)
		context.Session.IsNew = true
		go func() {
			s.SessionStore.SaveSession(context.Session)
		}()
	}
	(*context.Query.GetInput())[share.SESSION_PARAM_PRIVATE_PREFIX+"session"] = context.Session.SessionId.String() + "." + utils.CreateSign(context.Session.SessionId, s.SecretParam)
	(*context.Query.GetInput())[share.SESSION_PARAM_PRIVATE_PREFIX+"cookie"] = context.Session.SessionId.String() + "." + utils.CreateSign(context.Session.SessionId, s.SecretCookie)
}

func (s *SessionStore) LoadSession(context *plugin.Context) error {
	if context.Session != nil {
		return nil
	}
	var session *share.Session
	isCookie := false
	isParam := false
	if headers, ok := context.RequestHeaders["Cookie"]; ok {
		for _, header := range headers {
			if cookies, err := http.ParseCookie(header); err == nil {
				for _, cookie := range cookies {
					if cookie.Name != s.CookieName {
						continue
					}
					sess := strings.Split(cookie.Value, ".")
					idCookie, err := uuid.Parse(sess[0])
					if err != nil {
						continue
					}
					if utils.ValidSession(idCookie, sess[1], s.SecretCookie) {
						session, ok = s.SessionStore.LoadSession(idCookie)
						isCookie = ok
						break
					}
				}
			}
		}
	}
	if session != nil &&
		(session.SessionCheck == share.CookieType ||
			session.SessionCheck == share.ParamOrCookieType) {
		context.Session = session
		return nil
	}
	if obj, ok := context.Params["session"]; ok {
		if str, ok := (obj).(string); ok {
			sess := strings.Split(str, ".")
			if idParam, err := uuid.Parse(sess[0]); err == nil {
				if utils.ValidSession(idParam, sess[1], s.SecretParam) &&
					(!isCookie || session != nil && session.SessionId != idParam) {
					session, ok = s.SessionStore.LoadSession(idParam)
					isParam = ok
				}
			}
		}
	}
	if headers, ok := context.RequestHeaders["Ungate-Session"]; ok && (!isParam || !isCookie) {
		for _, header := range headers {
			sess := strings.Split(header, ".")
			if idParam, err := uuid.Parse(sess[0]); err == nil {
				if utils.ValidSession(idParam, sess[1], s.SecretParam) &&
					(!isCookie || !isParam || session != nil && session.SessionId != idParam) {
					session, ok = s.SessionStore.LoadSession(idParam)
					isParam = ok
					break
				}
			}
		}
	}
	if session != nil {
		switch true {
		case isCookie && (session.SessionCheck == share.CookieType || session.SessionCheck == share.ParamOrCookieType):
			context.Session = session
			return nil
		case isParam && (session.SessionCheck == share.ParamType || session.SessionCheck == share.ParamOrCookieType):
			context.Session = session
			return nil
		case isCookie && isParam && session.SessionCheck == share.ParamAndCookieType:
			context.Session = session
			return nil
		default:
			return nil
		}
	}
	return nil
}

type DataPlugin struct {
	Name     string
	Order    int
	Provider string
	Require  bool
	Default  bool
}

type AuthProvider struct {
	Name  string
	Order int
}

type RouterContext struct {
	ContextPlugin  plugin.ContextPlugin
	SessionStore   SessionStore
	MaxPostSize    int64
	MaxFileSize    int64
	MaxLogParamLen int
	LoggerLevel    string
	DataPlugin     []DataPlugin
	AuthProvider   []AuthProvider
	TimeZone       *time.Location
	DateFormat     string
	HiddenParam    []string
	SkipAccessLog  bool
	Helmet         *helmetHeaders
	Cors           *corsConfig
}

func readBodyToByte(body io.Reader, maxPostSize int64) (data []byte, err error) {
	var reader io.Reader = io.LimitReader(body, maxPostSize+1)
	data, err = io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxPostSize {
		return nil, errors.New("http: POST too large")
	}
	return data, err
}

func LoadRouterContext(router *gin.Engine) error {
	if err := uplugin.GetPluginManager().Init(); err != nil {
		return err
	}
	gConf := share.GetConfig()
	if arr, ok := gConf.GetConfigArray("plugin.context"); ok {
		for _, conf := range arr {
			if val, ok := conf.GetBool("disable"); ok && val {
				continue
			}
			name, ok := conf.GetString("name")
			if !ok {
				continue
			}
			path, ok := conf.GetString("path")
			if !ok {
				continue
			}
			plugin, err := uplugin.GetPluginManager().GetContextPlugin(name)
			if err != nil {
				return err
			}
			dataPlugins := make([]DataPlugin, 0)
			if arrData, ok := gConf.GetConfigArray("plugin.data"); ok {
				for _, confData := range arrData {
					if disable, ok := confData.GetBool("disable"); ok && disable {
						continue
					}
					if contextKey, ok := confData.GetString("context"); ok &&
						!utils.EqualsIgnoreCase(contextKey, "all") &&
						strings.Compare(contextKey, contextKey) != 0 {
						continue
					}
					namePlugin, ok := confData.GetString("name")
					if !ok {
						continue
					}
					dataPlugin := DataPlugin{
						Name:     namePlugin,
						Order:    100,
						Default:  false,
						Require:  false,
						Provider: "ALL",
					}
					if val, ok := confData.GetString("provider"); ok {
						dataPlugin.Provider = val
					}
					if val, ok := confData.GetInt("order"); ok {
						dataPlugin.Order = val
					}
					if val, ok := confData.GetBool("default"); ok {
						dataPlugin.Default = val
					}
					if val, ok := confData.GetBool("require"); ok {
						dataPlugin.Require = val
					}
					dataPlugins = append(dataPlugins, dataPlugin)
				}
			}
			sort.Slice(dataPlugins, func(i, j int) bool {
				return dataPlugins[i].Order < dataPlugins[j].Order
			})

			store := SessionStore{
				Context:      name,
				CookieName:   "essence.sid",
				SecretCookie: []byte("secret_cookie"),
				SecretParam:  []byte("secret_param"),
				SessionStore: session.NewInMemoryStore(),
			}
			if secret, ok := gConf.GetByte("server.secret"); ok {
				store.SecretCookie = append(secret, []byte("_cookie")...)
				store.SecretParam = append(secret, []byte("_param")...)
			}
			sessConf, ok := conf.GetConfig("sessionStore")
			if !ok {
				sessConf = share.NewConfig()
			}
			cookieParam, ok := sessConf.GetConfig("cookie")
			if !ok {
				cookieParam = share.NewConfig()
			}
			if cookieName, ok := cookieParam.GetString("name"); ok {
				store.CookieName = cookieName
			}
			cookie := http.Cookie{
				Name:     store.CookieName,
				Value:    "",
				Expires:  time.Now(),
				Secure:   false,
				HttpOnly: true,
			}
			if val, ok := cookieParam.GetInt("maxAge"); ok {
				cookie.MaxAge = val
			}
			if val, ok := cookieParam.GetBool("secure"); ok {
				cookie.Secure = val
			}
			if val, ok := cookieParam.GetBool("httpOnly"); ok {
				cookie.HttpOnly = val
			}
			if val, ok := cookieParam.GetBool("partitioned"); ok {
				cookie.Partitioned = val
			}
			if val, ok := cookieParam.GetString("domain"); ok {
				cookie.Domain = val
			}
			if val, ok := cookieParam.GetString("path"); ok {
				cookie.Path = val
			}
			if val, ok := cookieParam.GetString("sameSite"); ok {
				switch strings.ToUpper(val) {
				case "NONE":
					cookie.SameSite = http.SameSiteNoneMode
				case "LAX":
					cookie.SameSite = http.SameSiteLaxMode
				case "STRICT":
					cookie.SameSite = http.SameSiteStrictMode
				default:
					cookie.SameSite = http.SameSiteDefaultMode
				}
			}
			store.Cookie = &cookie

			if secret, ok := sessConf.GetByte("secret"); ok {
				store.SecretCookie = append(secret, []byte("_cookie_"+store.CookieName)...)
				store.SecretParam = append(secret, []byte("_param_"+store.CookieName)...)
			}

			if pl, ok := sessConf.GetString("plugin"); ok {
				store.SessionStore, err = session.GetStore(pl, sessConf)
				if err != nil {
					return err
				}
			}

			authProviders := make([]AuthProvider, 0)
			index := 1
			if arrData, ok := gConf.GetConfigArray("plugin.provider"); ok {
				for _, confData := range arrData {
					if disable, ok := confData.GetBool("disable"); ok && disable {
						continue
					}
					if contextKey, ok := confData.GetString("context"); ok &&
						!utils.EqualsIgnoreCase(contextKey, "all") &&
						strings.Compare(contextKey, contextKey) != 0 {
						continue
					}
					if val, ok := confData.GetString("plugin"); !ok ||
						(ok && !uplugin.GetPluginManager().IsAuthProviderPlugin(val)) {
						continue
					}
					namePlugin, ok := confData.GetString("name")
					if !ok {
						continue
					}
					if pl, err := uplugin.GetPluginManager().GetProviderPlugin(name, plugin.Name()); err == nil {
						err := pl.InitSessionStore(store.SessionStore)
						if err != nil {
							return err
						}
					}
					if disable, ok := confData.GetBool("notCheckSession"); ok && disable {
						continue
					}
					authProvider := AuthProvider{
						Name:  namePlugin,
						Order: index,
					}
					if val, ok := confData.GetInt("order"); ok {
						authProvider.Order = val
					}
					authProviders = append(authProviders, authProvider)
					index += 1
				}
			}
			sort.Slice(authProviders, func(i, j int) bool {
				return authProviders[i].Order < authProviders[j].Order
			})
			sessionStores = append(sessionStores, store)
			rctx := RouterContext{
				SessionStore:  store,
				ContextPlugin: plugin,
				MaxPostSize:   int64(10 << 20),
				DataPlugin:    dataPlugins,
				AuthProvider:  authProviders,
				TimeZone:      share.TIMEZONE_LOCATION,
				DateFormat:    share.JSON_DATE_FORMAT_DEFAULT,
				HiddenParam:   share.HIDDEN_PARAM,
				SkipAccessLog: false,
			}
			if val, ok := conf.GetBool("skipAccessLog"); ok {
				rctx.SkipAccessLog = val
			}
			if val, ok := conf.GetStringArray("hiddenParam"); ok {
				rctx.HiddenParam = val
			}
			rctx.MaxPostSize = contextLimit(conf, "maxPostSize", 10<<20)
			rctx.MaxFileSize = contextLimit(conf, "maxFileSize", 10<<20)
			rctx.MaxLogParamLen = int(contextLimit(conf, "maxLogParamLen", 2048))
			rctx.LoggerLevel = contextLoggerLevel(conf)
			if val, ok := conf.GetString("timeZone"); ok {
				rctx.TimeZone, _ = time.LoadLocation(val)
			}
			if val, ok := conf.GetString("dateFormat"); ok {
				rctx.DateFormat = val
			}
			helmet, err := loadHelmet(conf)
			if err != nil {
				return err
			}
			rctx.Helmet = helmet
			rctx.Cors = loadCors(conf)
			router.Any(path, func(ctx *gin.Context) {
				if rctx.Cors.handle(ctx) {
					return
				}
				rctx.Helmet.apply(ctx.Writer.Header())
				res, context, err := HandleContext(ctx, &rctx)
				if err != nil {
					if e, ok := err.(share.ProcessError); ok {
						res = e.GetResult()
					} else {
						context.Logger.Error("request", zap.Error(err))
						r := share.NewProcessError(500, err.Error())
						res = r.GetResult()
					}
					if conn := context.Query.GetConnection(); conn != nil {
						(*conn).RollBack()
					}
				}

				err = HandleResult(ctx, &rctx, res, context)
				if err != nil {
					ctx.AbortWithError(500, err)
					return
				}
			})
		}
	} else {
		return fmt.Errorf("%v", "Not found Context parameter")
	}

	return nil
}

func NewContext(ctx *gin.Context, routerContext *RouterContext) (*plugin.Context, error) {
	context := plugin.NewContext()
	context.ContextPlugin = routerContext.ContextPlugin
	context.Ctx = ctx.Request.Context()
	context.Method = ctx.Request.Method
	context.Params[share.REQUEST_REMOTE_ADDR_PARAM] = ctx.Request.RemoteAddr
	context.Params[share.REQUEST_HOST_ADDR_PARAM] = ctx.Request.Host
	context.RequestHeaders = ctx.Request.Header
	context.SessionStore = routerContext.SessionStore.SessionStore
	context.TimeZone = routerContext.TimeZone
	context.DateFormat = routerContext.DateFormat
	context.Logger = share.LoggerWithLevel(context.Logger, routerContext.LoggerLevel).With(zap.String("context_plugin", routerContext.ContextPlugin.Name()))
	for key, val := range ctx.Request.URL.Query() {
		if len(val) == 1 {
			context.Params[key] = val[0]
		} else {
			context.Params[key] = val
		}
	}
	if ctx.ContentType() == binding.MIMEPOSTForm {
		if ctx.Request.Method != http.MethodGet {
			b, err := readBodyToByte(ctx.Request.Body, routerContext.MaxPostSize)
			if err != nil {
				return nil, err
			}
			vs, err := url.ParseQuery(string(b))
			if err != nil {
				return nil, err
			}
			for key, val := range vs {
				if len(val) == 1 {
					context.Params[key] = val[0]
				} else {
					context.Params[key] = val
				}
			}
		}
	} else if ctx.ContentType() == binding.MIMEJSON {
		b, err := readBodyToByte(ctx.Request.Body, routerContext.MaxPostSize)
		if err != nil {
			return nil, err
		}
		context.Params[share.JSON_PARAM] = string(b)
	} else if ctx.ContentType() == binding.MIMEXML {
		b, err := readBodyToByte(ctx.Request.Body, routerContext.MaxPostSize)
		if err != nil {
			return nil, err
		}
		context.Params[share.XML_PARAM] = string(b)
	} else if ctx.ContentType() == binding.MIMEMultipartPOSTForm {
		if err := ctx.Request.ParseMultipartForm(routerContext.MaxPostSize); err != nil {
			return nil, err
		}
		if ctx.Request.MultipartForm != nil {
			for key, val := range ctx.Request.MultipartForm.Value {
				if len(val) == 1 {
					context.Params[key] = val[0]
				} else {
					context.Params[key] = val
				}
			}
			for key, val := range ctx.Request.MultipartForm.File {
				for _, file := range val {
					if routerContext.MaxFileSize > 0 && file.Size > routerContext.MaxFileSize {
						return nil, fmt.Errorf("upload file too large")
					}
				}
				if len(val) == 1 {
					context.Params[key] = val[0]
					context.Params[key+share.UPLOAD_FILE_NAME_SUFFIX] = val[0].Filename
					context.Params[key+share.UPLOAD_FILE_MIMETYPE_SUFFIX] = val[0].Header.Get(share.HEADER_NAME_CONTENT_TYPE)
					context.Params[key+share.UPLOAD_FILE_SIZE_SUFFIX] = val[0].Size
				} else {
					context.Params[key] = val
				}
			}
		}
	} else if ctx.Request.Method != http.MethodGet {
		b, err := readBodyToByte(ctx.Request.Body, routerContext.MaxPostSize)
		if err != nil {
			return nil, err
		}
		context.Params[share.RAW_PARAM] = b
	}

	for _, val := range ctx.Params {
		context.Params[val.Key] = val.Value
	}

	if plugin, ok := context.Params[share.PLUGIN_PARAM]; ok {
		switch pl := plugin.(type) {
		case string:
			if strings.HasPrefix(pl, "[") && strings.HasSuffix(pl, "]") {
				var arr []string
				if err := json.Unmarshal([]byte(pl), &arr); err == nil {
					for _, p := range arr {
						context.PluginName = append(context.PluginName, strings.TrimSpace(p))
					}
				}
			} else {
				for _, p := range strings.Split(pl, ",") {
					context.PluginName = append(context.PluginName, strings.TrimSpace(p))
				}
			}
		case []string:
			for _, p := range pl {
				context.PluginName = append(context.PluginName, strings.TrimSpace(p))
			}
		case []any:
			for _, p := range pl {
				if name, ok := p.(string); ok {
					context.PluginName = append(context.PluginName, strings.TrimSpace(name))
				}
			}
		}
	}

	if q, ok := context.Params[share.QUERYNAME_PARAM]; ok {
		if query, ok := q.(string); ok {
			context.QueryName = strings.ToUpper(strings.TrimSpace(query))
		}
	}

	if a, ok := context.Params[share.ACTION_PARAM]; ok {
		if action, ok := a.(string); ok {
			context.Action = plugin.FromStringAction(action)
		}
	}

	if q, ok := context.Params[share.PROVIDER_PARAM]; ok {
		if name, ok := q.(string); ok {
			context.ProviderName = name
		}
	}

	return &context, nil
}

func getAuthPlugins(context *plugin.Context, rctx *RouterContext) (res []plugin.AuthProviderPlugin, err error) {
	res = make([]plugin.AuthProviderPlugin, 0)
	for _, info := range rctx.AuthProvider {
		pl, e := uplugin.GetPluginManager().GetProviderPlugin(info.Name, context.ContextPlugin.Name())
		if e != nil {
			err = e
			return
		}
		if pl.PluginType == plugin.AuthProviderPluginType {
			res = append(res, pl.AuthProviderPlugin)
		}
	}
	return
}

func accessLog(context *plugin.Context, rctx *RouterContext) {
	if rctx.SkipAccessLog {
		return
	}
	go func() {
		sessionId := ""
		if context.Session != nil {
			sessionId = context.Session.SessionId.String()
		}
		query := context.Params[share.QUERYNAME_PARAM]
		fields := []zap.Field{
			zap.String("method", context.Method),
			zap.String("action", context.Action.String()),
			zap.Any("query", query),
		}
		if sessionId != "" {
			fields = append(fields, zap.String("session", sessionId))
		}
		if context.Logger.Level() == share.TraceLevel {
			conf := utils.NewValueMap()
			conf.LoadMap(context.Params)
			for _, key := range rctx.HiddenParam {
				if _, ok := conf.Get(key); ok {
					conf.Set(key, "***")
				}
			}
			params := conf.GetAllTreeJson()
			if rctx.MaxLogParamLen > 0 && len(params) > rctx.MaxLogParamLen {
				params = params[:rctx.MaxLogParamLen] + "..."
			}
			fields = append(fields, zap.String("params", params))
		}
		context.Logger.Info("access", fields...)
	}()
}

func HandleContext(ctx *gin.Context, rctx *RouterContext) (res *share.Result, context *plugin.Context, err error) {
	context, err = NewContext(ctx, rctx)
	if err != nil {
		return
	}
	authPlugins, e := getAuthPlugins(context, rctx)
	if e != nil {
		err = e
		return
	}
	for _, pl := range authPlugins {
		context.Logger.Log(share.TraceLevel, "Run BeforeSessionInit", zap.String("auth_provider", pl.Name()))
		e := pl.BeforeSessionInit(context)
		if e != nil {
			err = e
			return
		}
	}
	context.Logger.Log(share.TraceLevel, "Run LoadSession")
	err = rctx.SessionStore.LoadSession(context)
	if err != nil {
		return
	}
	for _, pl := range authPlugins {
		context.Logger.Log(share.TraceLevel, "Run AfterSessionInit", zap.String("auth_provider", pl.Name()))
		e := pl.AfterSessionInit(context)
		if e != nil {
			err = e
			return
		}
	}
	rctx.SessionStore.CheckSession(context)
	accessLog(context, rctx)
	switch strings.ToLower(context.QueryName) {
	case share.QUERY_GETSESSIONDATA:
		if context.Session != nil {
			res = share.NewSingleResultWithData(context.Session.Answer(false, rctx.SessionStore.SecretParam))
		} else {
			res = share.NewSingleResultWithData(nil)
		}
		return
	case share.QUERY_LOGOUT:
		res = share.NewSingleResultWithData(nil)
		if context.Session != nil {
			context.Session.Expire = time.Now()
			context.Session.IsNew = true
		}
		return
	}
	context.InitQuery()
	context.Logger.Log(share.TraceLevel, "Run InitContext Context")
	res, err = rctx.ContextPlugin.InitContext(context)
	if err != nil || res != nil {
		return
	}
	if context.Action == plugin.AuthAction && context.Method != "POST" {
		err = error_gate.REQUIRED_POST
		return
	}
	res, err = HandleProvider(context, rctx)
	if err != nil || (res != nil && res.Code == share.Break) {
		return
	}
	if res != nil {
		if res.Metadata == nil {
			res.Metadata = map[string]any{}
		}
		if key, ok := context.ResponseMetadata["cache_key"]; ok {
			res.Metadata["cache_key"] = key
		}
		if mode, ok := context.ResponseMetadata["cache"]; ok {
			res.Metadata["cache"] = mode
		}
	}
	r, err := rctx.ContextPlugin.HandleResult(res)
	if err != nil {
		return
	}
	if r != nil {
		res = r
	}
	return
}

// contextLimit читает лимит с записи context. Старый ключ в parameter тоже принимается.
// Нет значения — значение по умолчанию.
func contextLimit(conf *share.Config, key string, fallback int64) int64 {
	if conf == nil {
		return fallback
	}
	if v, ok := conf.GetInt(key); ok && v > 0 {
		return int64(v)
	}
	if param, ok := conf.GetConfig("parameter"); ok {
		if v, ok := param.GetInt(key); ok && v > 0 {
			return int64(v)
		}
	}
	return fallback
}

// contextLoggerLevel читает lvlLogger с записи context. Старый ключ lvl_logger и parameter тоже принимаются.
func contextLoggerLevel(conf *share.Config) string {
	if conf == nil {
		return ""
	}
	if v, ok := conf.GetString("lvlLogger"); ok && v != "" {
		return v
	}
	if v, ok := conf.GetString("lvl_logger"); ok && v != "" {
		return v
	}
	return pluginLoggerLevel(conf)
}

// pluginLoggerLevel читает lvlLogger из parameter записи.
func pluginLoggerLevel(conf *share.Config) string {
	if conf == nil {
		return ""
	}
	if param, ok := conf.GetConfig("parameter"); ok {
		if v, ok := param.GetString("lvlLogger"); ok && v != "" {
			return v
		}
		if v, ok := param.GetString("lvl_logger"); ok && v != "" {
			return v
		}
	}
	if v, ok := conf.GetString("lvlLogger"); ok && v != "" {
		return v
	}
	return ""
}

// providerLoggerLevel читает lvlLogger провайдера по имени экземпляра.
func providerLoggerLevel(name string) string {
	arr, ok := share.GetConfig().GetConfigArray("plugin.provider")
	if !ok {
		return ""
	}
	for _, conf := range arr {
		if n, ok := conf.GetString("name"); ok && n == name {
			return pluginLoggerLevel(conf)
		}
	}
	return ""
}
