package share_test

import (
	"fmt"
	"os"
	"share"
	"share/value"
	"testing"

	"github.com/go-playground/assert/v2"
)

func TestConfig(t *testing.T) {
	// Initialize the config
	config := share.GetConfig()

	// Test the default values
	var (
		val value.Value
		ok  bool
	)
	_, ok = config.Get("key1")
	assert.Equal(t, false, ok)

	// Test setting and getting values
	config.Set("key1", "new_value")
	val, _ = config.Get("key1")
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

	val, _ = config.Get("a.a")
	assert.Equal(t, 1, val)
	val, _ = config.GetInt("b.b")
	assert.Equal(t, 2, val)
	val, _ = config.GetInt("c.c")
	assert.Equal(t, 2, val)
	val, _ = config.GetTable("a")
	assert.Equal(t, "map[string]value.Value", fmt.Sprintf("%T", val))
	val, _ = config.GetString("key")
	assert.Equal(t, "test", val)
	val, _ = config.GetInt("object.a")
	assert.Equal(t, 1, val)
}
