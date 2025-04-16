package share_test

import (
	"fmt"
	"os"
	"share"
	"testing"

	"github.com/go-playground/assert/v2"
)

func TestConfig(t *testing.T) {
	// Initialize the config
	config := share.GetConfig()

	// Test the default values
	val, ok := config.Get("key1")
	assert.Equal(t, false, ok)

	// Test setting and getting values
	config.Set("key1", "new_value")
	val, ok = config.Get("key1")
	assert.Equal(t, "new_value", val)

	config.LoadYamlString(`
a:
  a: 1
  b: 2
  c: 3
b:
  a: 1
  b: "{{ .a.b }}"
c:
  a: 1
  b: 
  - 1
  - 2
  c: "{{ .b.b }}"
`)
	os.Setenv("TEST_ENV_KEY", "test")
	os.Setenv("TEST_ENV_OBJECT", `{"a": 1, "b": 2}`)
	os.Setenv("TEST_ENV_ARRAY", "[1, 2, 3]")
	config.LoadEnv("TEST_ENV_")
	fmt.Println(config)

	val, ok = config.Get("a.a")
	assert.Equal(t, 1, val)
	val, ok = config.GetInt("b.b")
	assert.Equal(t, 2, val)
	val, ok = config.GetInt("c.c")
	assert.Equal(t, 2, val)
	val, ok = config.GetTable("a")
	assert.Equal(t, "map[string]share.Value", fmt.Sprintf("%T", val))
	val, ok = config.GetString("key")
	assert.Equal(t, "test", val)
	val, ok = config.GetInt("object.a")
	assert.Equal(t, 1, val)
}
