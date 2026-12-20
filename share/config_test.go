package share_test

import (
	"fmt"
	"os"
	"share"
	"share/utils"
	"sort"
	"testing"

	"github.com/go-playground/assert/v2"
)

type TestObject struct {
	A int `json:"a"`
	B int `json:"b"`
	C int `json:"c"`
}

func TestConfig(t *testing.T) {
	// Initialize the config
	config := share.NewConfig()

	// Test the default values
	var (
		val utils.Value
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
	fmt.Println(config.GetAllJson())

	val, _ = config.Get("a.a")
	assert.Equal(t, 1, val)
	val, _ = config.GetInt("b.b")
	assert.Equal(t, 2, val)
	val, _ = config.GetInt("c.c")
	assert.Equal(t, 2, val)
	val, _ = config.GetTable("a")
	assert.Equal(t, "map[string]utils.Value", fmt.Sprintf("%T", val))
	val, _ = config.GetString("key")
	assert.Equal(t, "test", val)
	val, _ = config.GetInt("object.a")
	assert.Equal(t, 1, val)
	val, _ = config.GetTableArray("b")
	assert.Equal(t, "[]map[string]utils.Value", fmt.Sprintf("%T", val))
	val, _ = config.GetArray("b")
	assert.Equal(t, "[]utils.Value", fmt.Sprintf("%T", val))
	val, _ = config.GetFloat("b")
	assert.Equal(t, 0.0, val)
	val, _ = config.GetStringArray("b")
	keys, _ := val.([]string)
	sort.Strings(keys)
	assert.Equal(t, []string{"a", "b"}, keys)
	var obj TestObject
	config.GetValueToAny("a", &obj)
	assert.Equal(t, 1, obj.A)
	assert.Equal(t, 2, obj.B)
	assert.Equal(t, 3, obj.C)
}

func TestConfigArrayRoundTrip(t *testing.T) {
	c := share.NewConfig()
	if err := c.LoadYamlString(`
plugin:
  event:
    - name: a
      plugin: ev
      disable: true
      parameter:
        k: v
`); err != nil {
		t.Fatal(err)
	}
	arr, ok := c.GetConfigArray("plugin.event")
	if !ok || len(arr) != 1 {
		t.Fatalf("array %v %d", ok, len(arr))
	}
	name, _ := arr[0].GetString("name")
	plugin, _ := arr[0].GetString("plugin")
	if name != "a" || plugin != "ev" {
		t.Fatalf("name %q plugin %q", name, plugin)
	}
	dis, ok := arr[0].GetBool("disable")
	if !ok || !dis {
		t.Fatalf("disable %v %v", dis, ok)
	}
	param, ok := arr[0].GetConfig("parameter")
	if !ok {
		t.Fatal("parameter")
	}
	if k, ok := param.GetString("k"); !ok || k != "v" {
		t.Fatalf("k %q %v", k, ok)
	}
}
