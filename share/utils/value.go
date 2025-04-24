package utils

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	toml "github.com/pelletier/go-toml/v2"
	yaml "gopkg.in/yaml.v3"
)

type Value any
type ValueFlatMap map[string]Value
type ValueTime struct {
	time.Time
	Format   string
	Location *time.Location
}

func NewValueFlatMap() *ValueFlatMap {
	res := make(ValueFlatMap)
	return &res
}

func (r ValueTime) MarshalJSON() ([]byte, error) {
	// Step 1. Format the datetime as a Go string (no type conversion required).
	formatted := r.Time.In(r.Location).Format(r.Format)

	// Step 2. Marshal formatted to a JSON string. json.Marshal identifies
	// formatted as a Go string and then outputs it as a JSON string.
	return json.Marshal(formatted)
}

func (d *ValueTime) UnmarshalJSON(b []byte) error {
	// 1. Unmarshal b to a Go string. json.Unmarshal uses reflection
	// to identify s as a string and then interprets b as JSON string.
	var s string
	err := json.Unmarshal(b, &s)
	if err != nil {
		return fmt.Errorf("failed to unmarshal to a string: %w", err)
	}

	// 2. Parse the result using our desired format.
	t, err := time.Parse(d.Format, s)
	if err != nil {
		return fmt.Errorf("failed to parse time: %w", err)
	}

	// finally, assign the time value
	d.Time = t

	return nil
}

func (c *ValueFlatMap) Get(key string) (Value, bool) {
	if v, ok := (*c)[key]; ok {
		if val, ok := v.(string); ok {
			if strings.HasPrefix(val, "{") && strings.HasSuffix(val, "}") {
				if cache, err := JsonToMap(val); err == nil {
					v = cache
				}
			} else if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
				if cache, err := JsonToArray(val); err == nil {
					v = cache
				}
			}
		}
		return v, true
	}
	isExists := false
	for k := range *c {
		if strings.HasPrefix(k, key+".") || strings.HasPrefix(k, key+"[") {
			isExists = true
			break
		}
	}
	if isExists {
		return FlatMapToValue((*c), key, false, nil), true
	}
	return nil, false
}

func (c *ValueFlatMap) Set(key string, value Value) {
	FlatMapValue(value, (*c), key)
}

func (c *ValueFlatMap) GetAll() (res ValueFlatMap) {
	res = make(ValueFlatMap)
	buf, err := json.Marshal(c)
	if err != nil {
		return
	}
	err = json.Unmarshal(buf, &res)
	if err != nil {
		return
	}
	return
}

func (c *ValueFlatMap) GetAllTree() (res map[string]Value) {
	res = make(map[string]Value)
	buf, err := json.Marshal(FlatMapToValue((*c), "", false, nil))
	if err != nil {
		return
	}
	err = json.Unmarshal(buf, &res)
	if err != nil {
		return
	}
	return res
}

func (c *ValueFlatMap) GetAllJson() string {
	if buf, err := json.Marshal(c); err == nil {
		return string(buf)
	}
	return "{}"
}

func (c *ValueFlatMap) GetAllTreeJson() string {
	if buf, err := json.Marshal(FlatMapToValue((*c), "", false, nil)); err == nil {
		return string(buf)
	}
	return "{}"
}

func (c *ValueFlatMap) SetAll(cache map[string]Value) {
	for k, v := range cache {
		c.Set(k, v)
	}

}

func (c *ValueFlatMap) GetString(key string) (string, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case string:
			return val, true
		case int:
			return strconv.Itoa(val), true
		case float64:
			return strconv.FormatFloat(val, 'f', -1, 64), true
		case bool:
			if val {
				return "true", true
			} else {
				return "false", true
			}
		case []byte:
			return string(val), true
		case map[string]Value, map[string]any:
			if str, err := json.Marshal(val); err == nil {
				return string(str), true
			}
		case []Value, []any:
			if str, err := json.Marshal(val); err == nil {
				return string(str), true
			}
		case nil:
			return "", true
		default:
			if str, err := json.Marshal(val); err == nil {
				return string(str), true
			} else {
				return fmt.Sprint(val), true
			}
		}
	}
	return "", false
}

func (c *ValueFlatMap) GetByte(key string) ([]byte, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case string:
			return []byte(val), true
		case int:
			return []byte(strconv.Itoa(val)), true
		case float64:
			return []byte(strconv.FormatFloat(val, 'f', -1, 64)), true
		case bool:
			if val {
				return []byte("true"), true
			} else {
				return []byte("false"), true
			}
		case []byte:
			return val, true
		case map[string]Value, map[string]any:
			if str, err := json.Marshal(val); err == nil {
				return str, true
			}
		case []Value, []any:
			if str, err := json.Marshal(val); err == nil {
				return str, true
			}
		case nil:
			return []byte(""), true
		default:
			if str, err := json.Marshal(val); err == nil {
				return str, true
			} else {
				return []byte(fmt.Sprint(val)), true
			}
		}
	}
	return []byte{}, false
}

func (c *ValueFlatMap) GetInt(key string) (int, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case string:
			if i, err := strconv.Atoi(val); err == nil {
				return i, true
			}
		case int:
			return val, true
		case float64:
			return int(val), true
		}
	}
	return 0, false
}
func (c *ValueFlatMap) GetBool(key string) (bool, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case string:
			if b, err := strconv.ParseBool(val); err == nil {
				return b, true
			}
		case int, float64:
			if val == 1 {
				return true, true
			} else if val == 0 {
				return false, true
			}
		case bool:
			return val, true
		}
	}
	return false, false
}

func (c *ValueFlatMap) GetTable(key string) (map[string]Value, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case map[string]Value:
			return val, true
		case map[string]any:
			res := make(map[string]Value, len(val))
			for k, v := range val {
				res[k] = v
			}
			return res, true
		case string:
			if m, err := JsonToMap(val); err == nil {
				return m, true
			}
		}
	}
	return nil, false
}

func (c *ValueFlatMap) GetTableArray(key string) ([]map[string]Value, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case []map[string]Value:
			return val, true
		case []map[string]any:
			res := make([]map[string]Value, len(val))
			for k, v := range val {
				m := make(map[string]Value, len(v))
				for subK, subV := range v {
					m[subK] = subV
				}
				res[k] = m
			}
			return res, true
		case string:
			var result []map[string]Value
			err := json.Unmarshal([]byte(val), &result)
			if err == nil {
				return result, true
			}
		}
	}
	return nil, false
}

func (c *ValueFlatMap) GetArray(key string) ([]Value, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case []Value:
			return val, true
		case []any:
			res := make([]Value, len(val))
			for i, v := range val {
				res[i] = v
			}
			return res, true
		case string:
			if arr, err := JsonToArray(val); err == nil {
				return arr, true
			} else if m, err := JsonToMap(val); err == nil {
				arr := make([]Value, len(m))
				i := 0
				for _, subV := range m {
					arr[i] = subV
					i += 1
				}
				return arr, true
			}
		case map[string]any:
			arr := make([]Value, len(val))
			i := 0
			for _, subV := range val {
				arr[i] = subV
				i += 1
			}
			return arr, true
		case map[string]Value:
			arr := make([]Value, len(val))
			i := 0
			for _, subV := range val {
				arr[i] = subV
				i += 1
			}
			return arr, true
		}
	}
	return nil, false
}

func (c *ValueFlatMap) GetFloat(key string) (float64, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case string:
			if i, err := strconv.ParseFloat(val, 64); err == nil {
				return i, true
			}
		case int:
			return float64(val), true
		case float64:
			return val, true
		}
	}
	return 0, false
}

func (c *ValueFlatMap) GetStringArray(key string) ([]string, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case []string:
			return val, true
		case []any:
			res := make([]string, 0)
			for _, v := range val {
				if str, ok := v.(string); ok {
					res = append(res, str)
				}
			}
			return res, true
		case []Value:
			res := make([]string, 0)
			for _, v := range val {
				if str, ok := v.(string); ok {
					res = append(res, str)
				}
			}
			return res, true
		case string:
			if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
				var result []string
				if err := json.Unmarshal([]byte(val), &result); err == nil {
					return result, true
				}
			}
			arr := strings.Split(val, ",")
			return arr, true
		case map[string]any:
			keys := make([]string, len(val))
			i := 0
			for key := range val {
				keys[i] = key
				i += 1
			}
			return keys, true
		case map[string]Value:
			keys := make([]string, len(val))
			i := 0
			for key := range val {
				keys[i] = key
				i += 1
			}
			return keys, true
		}
	}
	return nil, false
}

func (c *ValueFlatMap) GetValueFlatMap(key string) (*ValueFlatMap, bool) {
	conf := make(ValueFlatMap)
	if v, ok := c.GetTable(key); ok {

		FlatMapValue(v, conf, "")

		return &conf, true
	}
	return &conf, false
}

func (c *ValueFlatMap) GetValueFlatMapArray(key string) ([]*ValueFlatMap, bool) {
	res := make([]*ValueFlatMap, 0)
	if v, ok := c.GetArray(key); ok {

		for _, item := range v {
			switch m := item.(type) {
			case map[string]Value:
				conf := make(ValueFlatMap)
				FlatMapValue(m, conf, "")

				res = append(res, &conf)
			case map[string]any:
				conf := make(ValueFlatMap)
				FlatMapValue(m, conf, "")

				res = append(res, &conf)
			}
		}
		return res, true
	}
	return res, false
}

func (c *ValueFlatMap) LoadFile(path string) error {
	if strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml") {
		return c.LoadYaml(path)
	} else if strings.HasSuffix(path, ".json") {
		return c.LoadJSON(path)
	} else if strings.HasSuffix(path, ".toml") {
		return c.LoadToml(path)
	} else if strings.HasSuffix(path, ".properties") {
		return c.LoadProperties(path)
	}
	return fmt.Errorf("unsupported file type")
}

func (c *ValueFlatMap) LoadYamlString(data string) error {
	cache := make(map[string]Value)
	if err := yaml.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	FlatMapValue(cache, (*c), "")

	return nil
}

func (c *ValueFlatMap) LoadYaml(path string) error {
	cache := make(map[string]Value)
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	decoder := yaml.NewDecoder(f)
	err = decoder.Decode(&cache)
	if err != nil {
		return err
	}
	FlatMapValue(cache, (*c), "")

	return nil
}

func (c *ValueFlatMap) LoadTomlString(data string) error {
	cache := make(map[string]Value)
	if err := toml.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	FlatMapValue(cache, (*c), "")

	return nil
}

func (c *ValueFlatMap) LoadToml(path string) error {
	cache := make(map[string]Value)
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	decoder := toml.NewDecoder(f)
	err = decoder.Decode(&cache)
	if err != nil {
		return err
	}
	FlatMapValue(cache, (*c), "")

	return nil
}

func (c *ValueFlatMap) LoadJsonString(data string) error {
	cache := make(map[string]Value)
	if err := json.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	FlatMapValue(cache, (*c), "")

	return nil
}

func (c *ValueFlatMap) LoadJSON(path string) error {
	cache := make(map[string]Value)
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	decoder := json.NewDecoder(f)
	err = decoder.Decode(&cache)
	if err != nil {
		return err
	}
	FlatMapValue(cache, (*c), "")

	return nil
}

func (c *ValueFlatMap) LoadPropertiesString(data string) error {
	config := make(map[string]Value)
	lines := strings.Split(data, "\n")
	for _, line := range lines {
		if equal := strings.Index(line, "="); equal >= 0 {
			if key := strings.TrimSpace(line[:equal]); len(key) > 0 {
				value := ""
				if len(line) > equal {
					value = strings.TrimSpace(line[equal+1:])
				}
				config[key] = value
			}
		}
	}
	FlatMapValue(config, (*c), "")

	return nil
}

func (c *ValueFlatMap) LoadProperties(path string) error {
	config := make(map[string]Value)
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if equal := strings.Index(line, "="); equal >= 0 {
			if key := strings.TrimSpace(line[:equal]); len(key) > 0 {
				value := ""
				if len(line) > equal {
					value = strings.TrimSpace(line[equal+1:])
				}
				config[key] = value
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}
	FlatMapValue(config, (*c), "")

	return nil
}

func (c *ValueFlatMap) LoadEnv(prefix string) error {
	cache := make(map[string]Value)
	env := Env()
	for k, v := range env {
		if strings.HasPrefix(k, prefix) {
			key := strings.TrimPrefix(k, prefix)
			if strings.ToUpper(key) == key {
				key = strings.ToLower(key)
				if strings.Contains(key, "_") {
					key = strings.ReplaceAll(key, "_", ".")
				}
			}

			cache[key] = v
			cache[strings.TrimPrefix(k, prefix)] = v
		}
	}
	FlatMapValue(cache, (*c), "")
	(*c)["tmp"] = os.TempDir()
	FlatMapValue(env, (*c), "global.env")

	return nil
}

func (c *ValueFlatMap) LoadMap(data map[string]any) error {
	cache := make(map[string]Value, len(data))
	for k, v := range data {
		cache[k] = v
	}
	FlatMapValue(cache, (*c), "")

	return nil
}
