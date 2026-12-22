package db

import (
	"strings"
	"testing"
)

func TestHiddenQueryParamsMasksSecrets(t *testing.T) {
	got := hiddenQueryParams(&map[string]any{
		"cv_login":    "ann",
		"cv_password": "secret",
		"json": map[string]any{
			"password": "nested",
			"token":    "abc",
			"ck_id":    "1",
		},
	})
	if strings.Contains(got, "secret") || strings.Contains(got, "nested") || strings.Contains(got, "abc") {
		t.Fatalf("secret leaked: %s", got)
	}
	if !strings.Contains(got, `"cv_login":"ann"`) || !strings.Contains(got, `"ck_id":"1"`) {
		t.Fatalf("visible params lost: %s", got)
	}
	if !strings.Contains(got, `"cv_password":"***"`) || !strings.Contains(got, `"password":"***"`) || !strings.Contains(got, `"token":"***"`) {
		t.Fatalf("mask missing: %s", got)
	}
}
