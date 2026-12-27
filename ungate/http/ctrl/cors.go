package ctrl

import (
	"encoding/json"
	"net/http"
	"regexp"
	"share"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// corsConfig — параметры CORS одного маршрута context.
type corsConfig struct {
	origin               string
	origins              []string
	originRe             *regexp.Regexp
	reflect              bool
	methods              string
	allowedHeaders       string
	exposedHeaders       string
	credentials          bool
	maxAge               string
	preflightContinue    bool
	optionsSuccessStatus int
}

// loadCors читает CORS с записи context. enableCors по умолчанию true, как в Node.
func loadCors(conf *share.Config) *corsConfig {
	enable := true
	if conf != nil {
		if v, ok := conf.GetBool("enableCors"); ok {
			enable = v
		} else if param, ok := conf.GetConfig("parameter"); ok {
			if v, ok := param.GetBool("enableCors"); ok {
				enable = v
			}
		}
	}
	if !enable {
		return nil
	}
	src := corsSource(conf)
	cfg := &corsConfig{
		origin:               "*",
		methods:              "GET,PUT,POST,DELETE",
		optionsSuccessStatus: 200,
	}
	if src == nil {
		return cfg
	}
	if sub, ok := src.GetConfig("cors"); ok {
		if origin, ok := corsListOrString(sub, "origin"); ok && origin != "" {
			if !cfg.setOrigin(origin) {
				return nil
			}
		}
		if methods, ok := corsListOrString(sub, "methods"); ok && methods != "" {
			cfg.methods = methods
		}
		if headers, ok := corsListOrString(sub, "allowedHeaders"); ok {
			cfg.allowedHeaders = headers
		}
		if headers, ok := corsListOrString(sub, "exposedHeaders"); ok {
			cfg.exposedHeaders = headers
		}
		if v, ok := sub.GetBool("credentials"); ok {
			cfg.credentials = v
		}
		if v, ok := sub.GetInt("maxAge"); ok {
			cfg.maxAge = strconv.Itoa(v)
		}
		if v, ok := sub.GetBool("preflightContinue"); ok {
			cfg.preflightContinue = v
		}
		if v, ok := sub.GetInt("optionsSuccessStatus"); ok && v > 0 {
			cfg.optionsSuccessStatus = v
		}
	}
	return cfg
}

// corsListOrString читает строку или JSON-массив и склеивает массив через запятую.
func corsListOrString(conf *share.Config, key string) (string, bool) {
	raw, ok := conf.GetString(key)
	if !ok {
		return "", false
	}
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
		var items []string
		if json.Unmarshal([]byte(raw), &items) == nil {
			return strings.Join(items, ","), true
		}
	}
	return raw, true
}

// corsSource берёт cors с записи context. Старый конфиг ещё может держать его в parameter.
func corsSource(conf *share.Config) *share.Config {
	if conf == nil {
		return nil
	}
	if _, ok := conf.GetConfig("cors"); ok {
		return conf
	}
	if param, ok := conf.GetConfig("parameter"); ok {
		return param
	}
	return conf
}

// setOrigin разбирает origin. false отключает CORS.
func (c *corsConfig) setOrigin(origin string) bool {
	switch strings.ToLower(origin) {
	case "false", "0":
		return false
	case "true", "1":
		c.reflect = true
		return true
	case "*":
		c.origin = "*"
		return true
	}
	if strings.HasPrefix(origin, "/") && strings.HasSuffix(origin, "/") && len(origin) > 1 {
		if re, err := regexp.Compile(origin[1 : len(origin)-1]); err == nil {
			c.originRe = re
			return true
		}
	}
	if strings.Contains(origin, ",") {
		for _, part := range strings.Split(origin, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				c.origins = append(c.origins, part)
			}
		}
		return true
	}
	c.origin = origin
	return true
}

// handle ставит заголовки CORS. true — preflight уже завершён.
func (c *corsConfig) handle(ctx *gin.Context) bool {
	if c == nil || ctx == nil {
		return false
	}
	header := ctx.Writer.Header()
	c.writeOrigin(header, ctx.GetHeader("Origin"))
	if c.credentials {
		header.Set("Access-Control-Allow-Credentials", "true")
	}
	if c.exposedHeaders != "" {
		header.Set("Access-Control-Expose-Headers", c.exposedHeaders)
	}
	if !strings.EqualFold(ctx.Request.Method, http.MethodOptions) {
		return false
	}
	header.Set("Access-Control-Allow-Methods", c.methods)
	allowed := c.allowedHeaders
	if allowed == "" {
		allowed = ctx.GetHeader("Access-Control-Request-Headers")
		addVary(header, "Access-Control-Request-Headers")
	}
	if allowed != "" {
		header.Set("Access-Control-Allow-Headers", allowed)
	}
	if c.maxAge != "" {
		header.Set("Access-Control-Max-Age", c.maxAge)
	}
	if c.preflightContinue {
		return false
	}
	header.Set("Content-Length", "0")
	ctx.Writer.WriteHeader(c.optionsSuccessStatus)
	return true
}

func (c *corsConfig) writeOrigin(header http.Header, requestOrigin string) {
	switch {
	case c.reflect || c.originRe != nil || len(c.origins) > 0:
		addVary(header, "Origin")
		if c.originAllowed(requestOrigin) && requestOrigin != "" {
			header.Set("Access-Control-Allow-Origin", requestOrigin)
		}
	case c.origin == "" || c.origin == "*":
		header.Set("Access-Control-Allow-Origin", "*")
	default:
		addVary(header, "Origin")
		header.Set("Access-Control-Allow-Origin", c.origin)
	}
}

func (c *corsConfig) originAllowed(origin string) bool {
	if c.reflect {
		return origin != ""
	}
	if c.originRe != nil {
		return c.originRe.MatchString(origin)
	}
	for _, item := range c.origins {
		if item == origin {
			return true
		}
	}
	return false
}

func addVary(header http.Header, value string) {
	current := header.Get("Vary")
	if current == "" {
		header.Set("Vary", value)
		return
	}
	for _, part := range strings.Split(current, ",") {
		if strings.EqualFold(strings.TrimSpace(part), value) {
			return
		}
	}
	header.Set("Vary", current+", "+value)
}
