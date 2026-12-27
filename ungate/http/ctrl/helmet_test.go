package ctrl

import (
	"net/http"
	"share"
	"strings"
	"testing"
)

func TestHelmetDefaults(t *testing.T) {
	h, err := buildHelmet(map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	header := http.Header{}
	header.Set("X-Powered-By", "Express")
	h.apply(header)
	want := map[string]string{
		"Content-Security-Policy":           "default-src 'self';base-uri 'self';font-src 'self' https: data:;form-action 'self';frame-ancestors 'self';img-src 'self' data:;object-src 'none';script-src 'self';script-src-attr 'none';style-src 'self' https: 'unsafe-inline';upgrade-insecure-requests",
		"Cross-Origin-Opener-Policy":        "same-origin",
		"Cross-Origin-Resource-Policy":      "same-origin",
		"Origin-Agent-Cluster":              "?1",
		"Referrer-Policy":                   "no-referrer",
		"Strict-Transport-Security":         "max-age=31536000; includeSubDomains",
		"X-Content-Type-Options":            "nosniff",
		"X-DNS-Prefetch-Control":            "off",
		"X-Download-Options":                "noopen",
		"X-Frame-Options":                   "SAMEORIGIN",
		"X-Permitted-Cross-Domain-Policies": "none",
		"X-XSS-Protection":                  "0",
	}
	for name, value := range want {
		if got := header.Get(name); got != value {
			t.Fatalf("%s = %q, want %q", name, got, value)
		}
	}
	if header.Get("X-Powered-By") != "" {
		t.Fatal("X-Powered-By left")
	}
	if header.Get("Cross-Origin-Embedder-Policy") != "" {
		t.Fatal("embedder policy should stay off")
	}
}

func TestHelmetDisabledAndCustom(t *testing.T) {
	conf := share.NewConfig()
	conf.Set("enableHelmet", false)
	h, err := loadHelmet(conf)
	if err != nil || h != nil {
		t.Fatalf("disabled %#v %v", h, err)
	}

	conf = share.NewConfig()
	conf.Set("helmet", map[string]any{
		"contentSecurityPolicy": map[string]any{
			"enable": true,
			"directives": map[string]any{
				"scriptSrc": "'self' https://cdn.example",
			},
		},
		"xFrameOptions":           map[string]any{"enable": true, "action": "deny"},
		"strictTransportSecurity": map[string]any{"enable": false},
	})
	h, err = loadHelmet(conf)
	if err != nil {
		t.Fatal(err)
	}
	header := http.Header{}
	h.apply(header)
	if header.Get("X-Frame-Options") != "DENY" {
		t.Fatalf("frame %q", header.Get("X-Frame-Options"))
	}
	if header.Get("Strict-Transport-Security") != "" {
		t.Fatal("hsts left")
	}
	csp := header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self' https://cdn.example") {
		t.Fatalf("csp %q", csp)
	}

	conf = share.NewConfig()
	conf.Set("parameter", map[string]any{
		"helmet": `{"contentSecurityPolicy":{"directives":{"scriptSrc":["'self'","https://cdn.example"]}},"xFrameOptions":{"action":"deny"}}`,
	})
	h, err = loadHelmet(conf)
	if err != nil {
		t.Fatal(err)
	}
	header = http.Header{}
	h.apply(header)
	if header.Get("X-Frame-Options") != "DENY" {
		t.Fatalf("json frame %q", header.Get("X-Frame-Options"))
	}
}

func TestHelmetBadConfig(t *testing.T) {
	if _, err := buildHelmet(map[string]any{"xFrameOptions": map[string]any{"action": "allow"}}); err == nil {
		t.Fatal("expected frame error")
	}
	conf := share.NewConfig()
	conf.Set("parameter", map[string]any{"helmet": "{bad"})
	h, err := loadHelmet(conf)
	if err != nil || h == nil {
		t.Fatalf("broken json %v %v", h, err)
	}
}
