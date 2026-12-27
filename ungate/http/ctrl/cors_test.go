package ctrl

import (
	"net/http"
	"net/http/httptest"
	"share"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCorsDefaultsAndPreflight(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := loadCors(share.NewConfig())
	if cfg == nil {
		t.Fatal("cors default on")
	}
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api", nil)
	ctx.Request.Header.Set("Origin", "http://localhost:3000")
	if cfg.handle(ctx) {
		t.Fatal("get finished")
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("origin %q", w.Header().Get("Access-Control-Allow-Origin"))
	}

	w = httptest.NewRecorder()
	ctx, _ = gin.CreateTestContext(w)
	ctx.Request = httptest.NewRequest(http.MethodOptions, "/api", nil)
	ctx.Request.Header.Set("Origin", "http://localhost:3000")
	ctx.Request.Header.Set("Access-Control-Request-Headers", "X-Token")
	if !cfg.handle(ctx) {
		t.Fatal("preflight should finish")
	}
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Methods") != "GET,PUT,POST,DELETE" {
		t.Fatalf("methods %q", w.Header().Get("Access-Control-Allow-Methods"))
	}
	if w.Header().Get("Access-Control-Allow-Headers") != "X-Token" {
		t.Fatalf("headers %q", w.Header().Get("Access-Control-Allow-Headers"))
	}
}

func TestCorsRecordAndDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	conf := share.NewConfig()
	conf.Set("enableCors", false)
	if loadCors(conf) != nil {
		t.Fatal("disabled")
	}

	conf = share.NewConfig()
	conf.Set("enableCors", true)
	conf.Set("cors", map[string]any{
		"origin":               "http://localhost:3000",
		"methods":              "GET,POST",
		"credentials":          true,
		"preflightContinue":    true,
		"optionsSuccessStatus": 200,
	})
	cfg := loadCors(conf)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = httptest.NewRequest(http.MethodOptions, "/api", nil)
	if cfg.handle(ctx) {
		t.Fatal("preflightContinue")
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Fatalf("origin %q", w.Header().Get("Access-Control-Allow-Origin"))
	}
	if w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatal("credentials")
	}
	if !strings.Contains(w.Header().Get("Vary"), "Origin") {
		t.Fatalf("vary %q", w.Header().Get("Vary"))
	}
}
