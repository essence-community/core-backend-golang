package share

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	utils "share/utils"

	json "encoding/json"

	toml "github.com/pelletier/go-toml/v2"
	yaml "gopkg.in/yaml.v3"
)

type Config struct {
	m           sync.RWMutex
	cache       utils.ValueFlatMap
	treeCache   map[string]utils.Value
	IsNotReload bool
}

var globalConfig = NewConfig()

func NewConfig() *Config {
	return &Config{
		cache:       make(utils.ValueFlatMap),
		treeCache:   make(map[string]utils.Value),
		IsNotReload: false,
	}
}

func GetConfig() *Config {
	return globalConfig
}

func (c *Config) Get(key string) (utils.Value, bool) {
	c.m.RLock()
	defer c.m.RUnlock()
	if v, ok := c.cache[key]; ok {
		if val, ok := v.(string); ok {
			if strings.HasPrefix(val, "{") && strings.HasSuffix(val, "}") {
				if cache, err := utils.JsonToMap(val); err == nil {
					v = cache
				}
			} else if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
				if cache, err := utils.JsonToArray(val); err == nil {
					v = cache
				}
			}
		}
		return v, true
	}
	isExists := false
	for k := range c.cache {
		if strings.HasPrefix(k, key+".") || strings.HasPrefix(k, key+"[") {
			isExists = true
			break
		}
	}
	if isExists {
		return utils.FlatMapToValue(c.cache, key, true, c.treeCache), true
	}
	return nil, false
}

func (c *Config) reloadCache() {
	if c.IsNotReload {
		return
	}
	v := utils.FlatMapToValue(c.cache, "", false, nil)
	switch val := v.(type) {
	case map[string]any:
		newMap := make(map[string]utils.Value, len(val))
		for subK, subV := range val {
			newMap[subK] = subV
		}
		c.treeCache = newMap
	case map[string]utils.Value:
		c.treeCache = val
	}
}

func (c *Config) Set(key string, value utils.Value) {
	c.m.Lock()
	defer c.m.Unlock()
	utils.FlatMapValue(value, c.cache, key)
	c.reloadCache()
}

func (c *Config) GetAll() (res utils.ValueFlatMap) {
	c.m.RLock()
	defer c.m.RUnlock()
	res = make(utils.ValueFlatMap)
	buf, err := json.Marshal(c.cache)
	if err != nil {
		return
	}
	err = json.Unmarshal(buf, &res)
	if err != nil {
		return
	}
	return
}

func (c *Config) GetAllTree() (res map[string]utils.Value) {
	c.m.RLock()
	defer c.m.RUnlock()
	res = make(map[string]utils.Value)
	buf, err := json.Marshal(c.treeCache)
	if err != nil {
		return
	}
	err = json.Unmarshal(buf, &res)
	if err != nil {
		return
	}
	return res
}

func (c *Config) GetAllJson() string {
	c.m.RLock()
	defer c.m.RUnlock()
	if buf, err := json.Marshal(c.cache); err == nil {
		return string(buf)
	}
	return "{}"
}

func (c *Config) GetAllTreeJson() string {
	c.m.RLock()
	defer c.m.RUnlock()
	if buf, err := json.Marshal(c.treeCache); err == nil {
		return string(buf)
	}
	return "{}"
}

func (c *Config) SetAll(cache map[string]utils.Value) {
	for k, v := range cache {
		c.Set(k, v)
	}
	c.reloadCache()
}

func (c *Config) GetString(key string) (string, bool) {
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
		case map[string]utils.Value, map[string]any:
			if str, err := json.Marshal(val); err == nil {
				return string(str), true
			}
		case []utils.Value, []any:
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

func (c *Config) GetByte(key string) ([]byte, bool) {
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
		case map[string]utils.Value, map[string]any:
			if str, err := json.Marshal(val); err == nil {
				return str, true
			}
		case []utils.Value, []any:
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

func (c *Config) GetInt(key string) (int, bool) {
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
func (c *Config) GetBool(key string) (bool, bool) {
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

func (c *Config) GetTable(key string) (map[string]utils.Value, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case map[string]utils.Value:
			return val, true
		case map[string]any:
			res := make(map[string]utils.Value, len(val))
			for k, v := range val {
				res[k] = v
			}
			return res, true
		case string:
			if m, err := utils.JsonToMap(val); err == nil {
				return m, true
			}
		}
	}
	return nil, false
}

func (c *Config) GetTableArray(key string) ([]map[string]utils.Value, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case []map[string]utils.Value:
			return val, true
		case []map[string]any:
			res := make([]map[string]utils.Value, len(val))
			for k, v := range val {
				m := make(map[string]utils.Value, len(v))
				for subK, subV := range v {
					m[subK] = subV
				}
				res[k] = m
			}
			return res, true
		case string:
			var result []map[string]utils.Value
			err := json.Unmarshal([]byte(val), &result)
			if err == nil {
				return result, true
			}
		}
	}
	return nil, false
}

func (c *Config) GetArray(key string) ([]utils.Value, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case []utils.Value:
			return val, true
		case []any:
			res := make([]utils.Value, len(val))
			for i, v := range val {
				res[i] = v
			}
			return res, true
		case string:
			if arr, err := utils.JsonToArray(val); err == nil {
				return arr, true
			} else if m, err := utils.JsonToMap(val); err == nil {
				arr := make([]utils.Value, len(m))
				i := 0
				for _, subV := range m {
					arr[i] = subV
					i += 1
				}
				return arr, true
			}
		case map[string]any:
			arr := make([]utils.Value, len(val))
			i := 0
			for _, subV := range val {
				arr[i] = subV
				i += 1
			}
			return arr, true
		case map[string]utils.Value:
			arr := make([]utils.Value, len(val))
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

func (c *Config) GetFloat(key string) (float64, bool) {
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

func (c *Config) GetStringArray(key string) ([]string, bool) {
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
		case []utils.Value:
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
		case map[string]utils.Value:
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

func (c *Config) GetConfig(key string) (*Config, bool) {
	if v, ok := c.GetTable(key); ok {
		conf := NewConfig()
		utils.FlatMapValue(v, conf.cache, "")
		conf.reloadCache()
		return conf, true
	}
	return NewConfig(), false
}

func (c *Config) GetConfigArray(key string) ([]*Config, bool) {
	if v, ok := c.GetArray(key); ok {
		res := make([]*Config, 0)
		for _, item := range v {
			switch m := item.(type) {
			case map[string]utils.Value:
				conf := NewConfig()
				utils.FlatMapValue(m, conf.cache, "")
				conf.reloadCache()
				res = append(res, conf)
			case map[string]any:
				conf := NewConfig()
				utils.FlatMapValue(m, conf.cache, "")
				conf.reloadCache()
				res = append(res, conf)
			}
		}
		return res, true
	}
	return nil, false
}

func (c *Config) LoadFile(path string) error {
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

func (c *Config) LoadYamlString(data string) error {
	c.m.Lock()
	defer c.m.Unlock()
	cache := make(map[string]utils.Value)
	if err := yaml.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	utils.FlatMapValue(cache, c.cache, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadYaml(path string) error {
	c.m.Lock()
	defer c.m.Unlock()
	cache := make(map[string]utils.Value)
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
	utils.FlatMapValue(cache, c.cache, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadTomlString(data string) error {
	c.m.Lock()
	defer c.m.Unlock()
	cache := make(map[string]utils.Value)
	if err := toml.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	utils.FlatMapValue(cache, c.cache, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadToml(path string) error {
	c.m.Lock()
	defer c.m.Unlock()
	cache := make(map[string]utils.Value)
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
	utils.FlatMapValue(cache, c.cache, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadJsonString(data string) error {
	c.m.Lock()
	defer c.m.Unlock()
	cache := make(map[string]utils.Value)
	if err := json.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	utils.FlatMapValue(cache, c.cache, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadJSON(path string) error {
	c.m.Lock()
	defer c.m.Unlock()
	cache := make(map[string]utils.Value)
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
	utils.FlatMapValue(cache, c.cache, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadPropertiesString(data string) error {
	c.m.Lock()
	defer c.m.Unlock()
	config := make(map[string]utils.Value)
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
	utils.FlatMapValue(config, c.cache, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadProperties(path string) error {
	c.m.Lock()
	defer c.m.Unlock()
	config := make(map[string]utils.Value)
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
	utils.FlatMapValue(config, c.cache, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadEnv(prefix string) error {
	c.m.Lock()
	defer c.m.Unlock()
	cache := make(map[string]utils.Value)
	env := utils.Env()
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
	utils.FlatMapValue(cache, c.cache, "")
	c.cache["tmp"] = os.TempDir()
	utils.FlatMapValue(env, c.cache, "global.env")
	c.reloadCache()
	return nil
}

func (c *Config) LoadMap(data map[string]any) error {
	c.m.Lock()
	defer c.m.Unlock()
	cache := make(map[string]utils.Value, len(data))
	for k, v := range data {
		cache[k] = v
	}
	utils.FlatMapValue(cache, c.cache, "")
	c.reloadCache()
	return nil
}
