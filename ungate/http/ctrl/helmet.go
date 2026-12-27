package ctrl

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"share"
	"sort"
	"strings"

	"go.uber.org/zap"
)

// helmetHeaders — заголовки Helmet одного маршрута context.
type helmetHeaders struct {
	set           [][2]string
	hidePoweredBy bool
}

var (
	cspDirectiveName = regexp.MustCompile(`^[a-z](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?$`)
	cspQuoted        = map[string]struct{}{
		"none": {}, "self": {}, "strict-dynamic": {}, "report-sample": {},
		"inline-speculation-rules": {}, "unsafe-inline": {}, "unsafe-eval": {},
		"unsafe-hashes": {}, "wasm-unsafe-eval": {},
	}
	cspDefaultOrder = []string{
		"default-src", "base-uri", "font-src", "form-action", "frame-ancestors",
		"img-src", "object-src", "script-src", "script-src-attr", "style-src",
		"upgrade-insecure-requests",
	}
)

// loadHelmet собирает заголовки Helmet с записи context. enableHelmet по умолчанию true.
func loadHelmet(conf *share.Config) (*helmetHeaders, error) {
	enable := true
	if conf != nil {
		if v, ok := conf.GetBool("enableHelmet"); ok {
			enable = v
		} else if param, ok := conf.GetConfig("parameter"); ok {
			if v, ok := param.GetBool("enableHelmet"); ok {
				enable = v
			}
		}
	}
	src := helmetSource(conf)
	if !enable {
		return nil, nil
	}
	opts, err := helmetOptions(src)
	if err != nil {
		return nil, err
	}
	return buildHelmet(opts)
}

// helmetSource берёт helmet с записи context. Старый конфиг ещё может держать его в parameter.
func helmetSource(conf *share.Config) *share.Config {
	if conf == nil {
		return nil
	}
	if _, ok := conf.GetConfig("helmet"); ok {
		return conf
	}
	if _, ok := conf.GetString("helmet"); ok {
		return conf
	}
	if param, ok := conf.GetConfig("parameter"); ok {
		return param
	}
	return conf
}

// helmetOptions читает вложенный конфиг helmet или старую JSON-строку. Битый JSON даёт значения по умолчанию.
func helmetOptions(param *share.Config) (map[string]any, error) {
	if param == nil {
		return map[string]any{}, nil
	}
	if cfg, ok := param.GetConfig("helmet"); ok {
		var opts map[string]any
		if err := json.Unmarshal([]byte(cfg.GetAllTreeJson()), &opts); err == nil && opts != nil {
			return normalizeHelmetOptions(opts), nil
		}
	}
	raw, ok := param.GetString("helmet")
	if !ok {
		return map[string]any{}, nil
	}
	raw = strings.TrimSpace(raw)
	if raw == "" || !strings.HasPrefix(raw, "{") || !strings.HasSuffix(raw, "}") {
		return map[string]any{}, nil
	}
	var opts map[string]any
	if err := json.Unmarshal([]byte(raw), &opts); err != nil {
		zap.L().Warn("parse helmet config", zap.String("value", raw), zap.Error(err))
		return map[string]any{}, nil
	}
	if opts == nil {
		return map[string]any{}, nil
	}
	return normalizeHelmetOptions(opts), nil
}

// normalizeHelmetOptions приводит форму конфига и флаги 0/1 к опциям Helmet.
func normalizeHelmetOptions(opts map[string]any) map[string]any {
	out := map[string]any{}
	for key, value := range opts {
		out[key] = value
	}
	for _, key := range []string{
		"contentSecurityPolicy", "crossOriginEmbedderPolicy", "crossOriginOpenerPolicy",
		"crossOriginResourcePolicy", "referrerPolicy", "strictTransportSecurity", "hsts",
		"xDnsPrefetchControl", "dnsPrefetchControl", "xFrameOptions", "frameguard",
		"xPermittedCrossDomainPolicies", "permittedCrossDomainPolicies",
	} {
		if value, ok := out[key]; ok {
			out[key] = normalizeHelmetModule(key, value)
		}
	}
	for _, key := range []string{
		"originAgentCluster", "xContentTypeOptions", "noSniff", "xDownloadOptions", "ieNoOpen",
		"xPoweredBy", "hidePoweredBy", "xXssProtection", "xssFilter",
	} {
		if value, ok := out[key]; ok {
			out[key] = helmetBool(value)
		}
	}
	return out
}

// normalizeHelmetModule переводит вложенный блок с enable в опцию Helmet.
func normalizeHelmetModule(key string, value any) any {
	if b, ok := helmetBoolValue(value); ok {
		return b
	}
	m, ok := value.(map[string]any)
	if !ok {
		return value
	}
	copied := map[string]any{}
	for child, item := range m {
		copied[child] = item
	}
	if key == "contentSecurityPolicy" {
		if raw, ok := copied["reportOnly"]; ok {
			copied["reportOnly"] = helmetBool(raw)
		}
		if raw, ok := copied["useDefaults"]; ok {
			copied["useDefaults"] = helmetBool(raw)
		}
		if dirs, ok := copied["directives"].(map[string]any); ok {
			copied["directives"] = normalizeCSPDirectives(dirs)
		}
	}
	if raw, ok := copied["enable"]; ok {
		if !helmetBool(raw) {
			return false
		}
		delete(copied, "enable")
		if len(copied) == 0 {
			return true
		}
	}
	for _, flag := range []string{"includeSubDomains", "preload", "allow"} {
		if raw, ok := copied[flag]; ok {
			copied[flag] = helmetBool(raw)
		}
	}
	return copied
}

// normalizeCSPDirectives переводит строки формы в списки источников.
func normalizeCSPDirectives(dirs map[string]any) map[string]any {
	out := map[string]any{}
	for key, value := range dirs {
		if key == "upgradeInsecureRequests" || key == "upgrade-insecure-requests" {
			if helmetBool(value) {
				out["upgrade-insecure-requests"] = []any{}
			} else {
				out["upgrade-insecure-requests"] = nil
			}
			continue
		}
		if s, ok := value.(string); ok {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			parts := strings.Fields(s)
			items := make([]any, len(parts))
			for i, part := range parts {
				items[i] = part
			}
			out[key] = items
			continue
		}
		out[key] = value
	}
	return out
}

func helmetBool(value any) bool {
	b, ok := helmetBoolValue(value)
	return ok && b
}

func helmetBoolValue(value any) (bool, bool) {
	switch n := value.(type) {
	case bool:
		return n, true
	case float64:
		return n != 0, true
	case int:
		return n != 0, true
	case int64:
		return n != 0, true
	case string:
		switch strings.ToLower(strings.TrimSpace(n)) {
		case "1", "true", "yes", "on":
			return true, true
		case "0", "false", "no", "off":
			return false, true
		}
	}
	return false, false
}

// buildHelmet повторяет набор заголовков helmet 8.
func buildHelmet(opts map[string]any) (*helmetHeaders, error) {
	if opts == nil {
		opts = map[string]any{}
	}
	opts = normalizeHelmetOptions(opts)
	out := &helmetHeaders{}
	if err := addHelmetHeader(out, opts, "contentSecurityPolicy", "", contentSecurityPolicyHeader); err != nil {
		return nil, err
	}
	if v, ok := opts["crossOriginEmbedderPolicy"]; ok && v != false {
		name, value, err := policyHeader("Cross-Origin-Embedder-Policy", v, "require-corp", "require-corp", "credentialless", "unsafe-none")
		if err != nil {
			return nil, err
		}
		out.set = append(out.set, [2]string{name, value})
	}
	if err := addHelmetHeader(out, opts, "crossOriginOpenerPolicy", "", func(v any) (string, string, error) {
		return policyHeader("Cross-Origin-Opener-Policy", v, "same-origin", "same-origin", "same-origin-allow-popups", "noopener-allow-popups", "unsafe-none")
	}); err != nil {
		return nil, err
	}
	if err := addHelmetHeader(out, opts, "crossOriginResourcePolicy", "", func(v any) (string, string, error) {
		return policyHeader("Cross-Origin-Resource-Policy", v, "same-origin", "same-origin", "same-site", "cross-origin")
	}); err != nil {
		return nil, err
	}
	if v, exists := opts["originAgentCluster"]; !exists || !helmetFalse(v) {
		out.set = append(out.set, [2]string{"Origin-Agent-Cluster", "?1"})
	}
	if err := addHelmetHeader(out, opts, "referrerPolicy", "", referrerPolicyHeader); err != nil {
		return nil, err
	}
	if err := addHelmetAlias(out, opts, "strictTransportSecurity", "hsts", hstsHeader); err != nil {
		return nil, err
	}
	if err := addHelmetAlias(out, opts, "xContentTypeOptions", "noSniff", fixedHeader("X-Content-Type-Options", "nosniff")); err != nil {
		return nil, err
	}
	if err := addHelmetAlias(out, opts, "xDnsPrefetchControl", "dnsPrefetchControl", dnsPrefetchHeader); err != nil {
		return nil, err
	}
	if err := addHelmetAlias(out, opts, "xDownloadOptions", "ieNoOpen", fixedHeader("X-Download-Options", "noopen")); err != nil {
		return nil, err
	}
	if err := addHelmetAlias(out, opts, "xFrameOptions", "frameguard", frameOptionsHeader); err != nil {
		return nil, err
	}
	if err := addHelmetAlias(out, opts, "xPermittedCrossDomainPolicies", "permittedCrossDomainPolicies", crossDomainHeader); err != nil {
		return nil, err
	}
	hide, err := helmetFlag(opts, "xPoweredBy", "hidePoweredBy", true)
	if err != nil {
		return nil, err
	}
	out.hidePoweredBy = hide
	if err := addHelmetAlias(out, opts, "xXssProtection", "xssFilter", fixedHeader("X-XSS-Protection", "0")); err != nil {
		return nil, err
	}
	return out, nil
}

// apply ставит заголовки Helmet до записи ответа.
func (h *helmetHeaders) apply(header http.Header) {
	if h == nil || header == nil {
		return
	}
	if h.hidePoweredBy {
		header.Del("X-Powered-By")
	}
	for _, item := range h.set {
		header.Set(item[0], item[1])
	}
}

func addHelmetHeader(out *helmetHeaders, opts map[string]any, key, _ string, build func(any) (string, string, error)) error {
	v, ok := opts[key]
	if ok && helmetFalse(v) {
		return nil
	}
	if !ok || helmetTrue(v) {
		v = true
	}
	name, value, err := build(v)
	if err != nil {
		return err
	}
	out.set = append(out.set, [2]string{name, value})
	return nil
}

func addHelmetAlias(out *helmetHeaders, opts map[string]any, key, legacy string, build func(any) (string, string, error)) error {
	_, hasKey := opts[key]
	_, hasLegacy := opts[legacy]
	if hasKey && hasLegacy {
		return fmt.Errorf("%s option was specified twice. Remove the %s option", key, legacy)
	}
	merged := map[string]any{}
	if hasKey {
		merged[key] = opts[key]
	} else if hasLegacy {
		merged[key] = opts[legacy]
	}
	return addHelmetHeader(out, merged, key, "", build)
}

func helmetFlag(opts map[string]any, key, legacy string, fallback bool) (bool, error) {
	_, hasKey := opts[key]
	_, hasLegacy := opts[legacy]
	if hasKey && hasLegacy {
		return false, fmt.Errorf("%s option was specified twice. Remove the %s option", key, legacy)
	}
	v, ok := opts[key]
	if !ok {
		v, ok = opts[legacy]
	}
	if !ok {
		return fallback, nil
	}
	if b, ok := helmetBoolValue(v); ok {
		return b, nil
	}
	return fallback, nil
}

func helmetFalse(v any) bool {
	b, ok := helmetBoolValue(v)
	return ok && !b
}

func helmetTrue(v any) bool {
	b, ok := helmetBoolValue(v)
	return ok && b
}

func fixedHeader(name, value string) func(any) (string, string, error) {
	return func(any) (string, string, error) {
		return name, value, nil
	}
}

func policyHeader(name string, opt any, fallback string, allowed ...string) (string, string, error) {
	policy := fallback
	if opt != true && opt != nil {
		m, ok := opt.(map[string]any)
		if !ok {
			return "", "", fmt.Errorf("%s does not support the %v policy", name, opt)
		}
		if p, ok := m["policy"].(string); ok {
			policy = p
		}
	}
	for _, item := range allowed {
		if policy == item {
			return name, policy, nil
		}
	}
	return "", "", fmt.Errorf("%s does not support the %q policy", name, policy)
}

func referrerPolicyHeader(opt any) (string, string, error) {
	tokens := []string{"no-referrer"}
	if opt != true && opt != nil {
		m, ok := opt.(map[string]any)
		if !ok {
			return "", "", fmt.Errorf("Referrer-Policy received an unexpected policy token %v", opt)
		}
		switch policy := m["policy"].(type) {
		case string:
			tokens = []string{policy}
		case []any:
			tokens = tokens[:0]
			for _, item := range policy {
				s, ok := item.(string)
				if !ok {
					return "", "", fmt.Errorf("Referrer-Policy received an unexpected policy token %v", item)
				}
				tokens = append(tokens, s)
			}
		case nil:
		default:
			return "", "", fmt.Errorf("Referrer-Policy received an unexpected policy token %v", policy)
		}
	}
	if len(tokens) == 0 {
		return "", "", fmt.Errorf("Referrer-Policy received no policy tokens")
	}
	allowed := map[string]struct{}{
		"no-referrer": {}, "no-referrer-when-downgrade": {}, "same-origin": {}, "origin": {},
		"strict-origin": {}, "origin-when-cross-origin": {}, "strict-origin-when-cross-origin": {},
		"unsafe-url": {}, "": {},
	}
	seen := map[string]struct{}{}
	for _, token := range tokens {
		if _, ok := allowed[token]; !ok {
			return "", "", fmt.Errorf("Referrer-Policy received an unexpected policy token %q", token)
		}
		if _, ok := seen[token]; ok {
			return "", "", fmt.Errorf("Referrer-Policy received a duplicate policy token %q", token)
		}
		seen[token] = struct{}{}
	}
	return "Referrer-Policy", strings.Join(tokens, ","), nil
}

func hstsHeader(opt any) (string, string, error) {
	maxAge := 365 * 24 * 60 * 60
	include := true
	preload := false
	if opt != true && opt != nil {
		m, ok := opt.(map[string]any)
		if !ok {
			return "", "", fmt.Errorf("Strict-Transport-Security: %v is not a valid value", opt)
		}
		if _, ok := m["maxage"]; ok {
			return "", "", fmt.Errorf("Strict-Transport-Security received an unsupported property, `maxage`. Did you mean to pass `maxAge`?")
		}
		if _, ok := m["includeSubdomains"]; ok {
			return "", "", fmt.Errorf("Strict-Transport-Security middleware should use `includeSubDomains` instead of `includeSubdomains`")
		}
		if raw, ok := m["maxAge"]; ok {
			n, ok := asNumber(raw)
			if !ok || n < 0 || math.IsInf(n, 0) || math.IsNaN(n) {
				return "", "", fmt.Errorf("Strict-Transport-Security: %v is not a valid value for maxAge", raw)
			}
			maxAge = int(math.Floor(n))
		}
		if raw, ok := m["includeSubDomains"]; ok {
			include = truthy(raw)
		}
		if raw, ok := m["preload"]; ok {
			preload = truthy(raw)
		}
	}
	parts := []string{fmt.Sprintf("max-age=%d", maxAge)}
	if include {
		parts = append(parts, "includeSubDomains")
	}
	if preload {
		parts = append(parts, "preload")
	}
	return "Strict-Transport-Security", strings.Join(parts, "; "), nil
}

func dnsPrefetchHeader(opt any) (string, string, error) {
	allow := false
	if opt != true && opt != nil {
		if m, ok := opt.(map[string]any); ok {
			allow = truthy(m["allow"])
		}
	}
	if allow {
		return "X-DNS-Prefetch-Control", "on", nil
	}
	return "X-DNS-Prefetch-Control", "off", nil
}

func frameOptionsHeader(opt any) (string, string, error) {
	action := "sameorigin"
	if opt != true && opt != nil {
		m, ok := opt.(map[string]any)
		if !ok {
			return "", "", fmt.Errorf("X-Frame-Options received an invalid action %v", opt)
		}
		if raw, ok := m["action"].(string); ok {
			action = raw
		}
	}
	switch strings.ToUpper(action) {
	case "SAME-ORIGIN", "SAMEORIGIN":
		return "X-Frame-Options", "SAMEORIGIN", nil
	case "DENY":
		return "X-Frame-Options", "DENY", nil
	default:
		return "", "", fmt.Errorf("X-Frame-Options received an invalid action %q", action)
	}
}

func crossDomainHeader(opt any) (string, string, error) {
	policy := "none"
	if opt != true && opt != nil {
		m, ok := opt.(map[string]any)
		if !ok {
			return "", "", fmt.Errorf("X-Permitted-Cross-Domain-Policies does not support %v", opt)
		}
		if raw, ok := m["permittedPolicies"].(string); ok {
			policy = raw
		}
	}
	switch policy {
	case "none", "master-only", "by-content-type", "all":
		return "X-Permitted-Cross-Domain-Policies", policy, nil
	default:
		return "", "", fmt.Errorf("X-Permitted-Cross-Domain-Policies does not support %q", policy)
	}
}

func contentSecurityPolicyHeader(opt any) (string, string, error) {
	header := "Content-Security-Policy"
	useDefaults := true
	directives := map[string]any{}
	if opt != true && opt != nil {
		m, ok := opt.(map[string]any)
		if !ok {
			return "", "", fmt.Errorf("Content-Security-Policy received an invalid options value")
		}
		if helmetTrue(m["reportOnly"]) {
			header = "Content-Security-Policy-Report-Only"
		}
		if raw, ok := m["useDefaults"]; ok {
			useDefaults = truthy(raw)
		}
		if raw, ok := m["directives"].(map[string]any); ok {
			directives = raw
		}
	}
	value, err := buildCSP(useDefaults, directives)
	if err != nil {
		return "", "", err
	}
	return header, value, nil
}

// buildCSP собирает значение Content-Security-Policy как helmet 8.
func buildCSP(useDefaults bool, raw map[string]any) (string, error) {
	values := map[string][]string{}
	order := make([]string, 0, len(cspDefaultOrder)+len(raw))
	if useDefaults {
		for _, name := range cspDefaultOrder {
			values[name] = defaultCSPDirective(name)
			order = append(order, name)
		}
	}
	seen := map[string]struct{}{}
	extra := make([]string, 0)
	for rawName, rawValue := range raw {
		if rawName == "" || !cspDirectiveName.MatchString(rawName) {
			return "", fmt.Errorf("Content-Security-Policy received an invalid directive name %q", rawName)
		}
		name := dashify(rawName)
		if _, ok := seen[name]; ok {
			return "", fmt.Errorf("Content-Security-Policy received a duplicate directive %q", name)
		}
		seen[name] = struct{}{}
		if rawValue == nil {
			if name == "default-src" {
				return "", fmt.Errorf("Content-Security-Policy needs a default-src but it was set to null")
			}
			delete(values, name)
			continue
		}
		list, err := cspValues(name, rawValue)
		if err != nil {
			return "", err
		}
		if _, ok := values[name]; !ok {
			extra = append(extra, name)
		}
		values[name] = list
	}
	sort.Strings(extra)
	order = append(order, extra...)
	parts := make([]string, 0, len(order))
	hasDefault := false
	for _, name := range order {
		list, ok := values[name]
		if !ok {
			continue
		}
		if name == "default-src" {
			hasDefault = true
		}
		if len(list) == 0 {
			parts = append(parts, name)
			continue
		}
		parts = append(parts, name+" "+strings.Join(list, " "))
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("Content-Security-Policy has no directives")
	}
	if !hasDefault {
		return "", fmt.Errorf("Content-Security-Policy needs a default-src")
	}
	return strings.Join(parts, ";"), nil
}

func defaultCSPDirective(name string) []string {
	switch name {
	case "default-src", "base-uri", "form-action", "frame-ancestors", "script-src":
		return []string{"'self'"}
	case "font-src":
		return []string{"'self'", "https:", "data:"}
	case "img-src":
		return []string{"'self'", "data:"}
	case "object-src", "script-src-attr":
		return []string{"'none'"}
	case "style-src":
		return []string{"'self'", "https:", "'unsafe-inline'"}
	default:
		return []string{}
	}
}

func cspValues(name string, raw any) ([]string, error) {
	var items []any
	switch v := raw.(type) {
	case string:
		parts := strings.Fields(v)
		items = make([]any, len(parts))
		for i, part := range parts {
			items[i] = part
		}
	case []any:
		items = v
	case []string:
		items = make([]any, len(v))
		for i, s := range v {
			items[i] = s
		}
	default:
		return nil, fmt.Errorf("Content-Security-Policy received an invalid directive value for %q", name)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		s, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("Content-Security-Policy received an invalid directive value for %q", name)
		}
		if strings.ContainsAny(s, ";,") {
			return nil, fmt.Errorf("Content-Security-Policy received an invalid directive value for %q", name)
		}
		if _, quoted := cspQuoted[s]; quoted || strings.HasPrefix(s, "nonce-") || strings.HasPrefix(s, "sha256-") || strings.HasPrefix(s, "sha384-") || strings.HasPrefix(s, "sha512-") {
			return nil, fmt.Errorf("Content-Security-Policy received an invalid directive value for %q. %q should be quoted", name, s)
		}
		out = append(out, s)
	}
	return out, nil
}

func dashify(name string) string {
	var b strings.Builder
	for _, r := range name {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('-')
			b.WriteRune(r + ('a' - 'A'))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func asNumber(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func truthy(v any) bool {
	switch n := v.(type) {
	case bool:
		return n
	case nil:
		return false
	default:
		return true
	}
}
