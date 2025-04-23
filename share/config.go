package share

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	utils "share/utils"
	value "share/value"

	json "encoding/json"

	toml "github.com/pelletier/go-toml/v2"
	yaml "gopkg.in/yaml.v3"
)

type Config struct {
	cache     map[string]value.Value
	treeCache map[string]value.Value
}

type GlobalConfig struct {
	sync.Mutex
	sync.Once
	Config
}

var globalConfig = NewGlobalConfig()

func NewGlobalConfig() GlobalConfig {
	return GlobalConfig{
		Config: Config{
			cache:     make(map[string]value.Value),
			treeCache: make(map[string]value.Value),
		},
	}
}

func NewConfig() Config {
	return Config{
		cache: make(map[string]value.Value),
	}
}

func GetConfig() *GlobalConfig {
	globalConfig.Lock()
	defer globalConfig.Unlock()
	return &globalConfig
}

func (c *Config) Get(key string) (value.Value, bool) {
	if v, ok := c.cache[key]; ok {
		if val, ok := v.(string); ok {
			v = utils.Format(val, FlatConfigToValue(c, "", false, nil), 0)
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
		return FlatConfigToValue(c, key, true, c.treeCache), true
	}
	return nil, false
}

func (c *Config) reloadCache() {
	v := FlatConfigToValue(c, "", false, nil)
	switch val := v.(type) {
	case map[string]any:
		newMap := make(map[string]value.Value, len(val))
		for subK, subV := range val {
			newMap[subK] = subV
		}
		c.treeCache = newMap
	case map[string]value.Value:
		c.treeCache = val
	}
}

func (c *Config) Set(key string, value value.Value) {
	if _, ok := c.cache[key]; ok {
		c.cache[key] = value
	} else {
		c.cache[key] = value
	}
	c.reloadCache()
}

func (c *Config) GetAll() map[string]value.Value {
	return c.cache
}

func (c *Config) GetAllTree() map[string]value.Value {
	return c.treeCache
}

func (c *Config) GetAllJson() string {
	if buf, err := json.Marshal(c.cache); err == nil {
		return string(buf)
	}
	return "{}"
}

func (c *Config) GetAllTreeJson() string {
	if buf, err := json.Marshal(c.treeCache); err == nil {
		return string(buf)
	}
	return "{}"
}

func (c *Config) SetAll(cache map[string]value.Value) {
	for k, v := range cache {
		if _, ok := c.cache[k]; ok {
			c.cache[k] = v
		} else {
			c.cache[k] = v
		}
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
		case map[string]value.Value, map[string]any:
			if str, err := json.Marshal(val); err == nil {
				return string(str), true
			}
		case []value.Value, []any:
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
		case map[string]value.Value, map[string]any:
			if str, err := json.Marshal(val); err == nil {
				return str, true
			}
		case []value.Value, []any:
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

func (c *Config) GetTable(key string) (map[string]value.Value, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case map[string]value.Value:
			return val, true
		case map[string]any:
			res := make(map[string]value.Value, len(val))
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

func (c *Config) GetTableArray(key string) ([]map[string]value.Value, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case []map[string]value.Value:
			return val, true
		case []map[string]any:
			res := make([]map[string]value.Value, len(val))
			for k, v := range val {
				m := make(map[string]value.Value, len(v))
				for subK, subV := range v {
					m[subK] = subV
				}
				res[k] = m
			}
			return res, true
		case string:
			var result []map[string]value.Value
			err := json.Unmarshal([]byte(val), &result)
			if err == nil {
				return result, true
			}
		}
	}
	return nil, false
}

func (c *Config) GetArray(key string) ([]value.Value, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case []value.Value:
			return val, true
		case []any:
			res := make([]value.Value, len(val))
			for i, v := range val {
				res[i] = v
			}
			return res, true
		case string:
			if arr, err := utils.JsonToArray(val); err == nil {
				return arr, true
			} else if m, err := utils.JsonToMap(val); err == nil {
				arr := make([]value.Value, len(m))
				i := 0
				for _, subV := range m {
					arr[i] = subV
					i += 1
				}
				return arr, true
			}
		case map[string]any:
			arr := make([]value.Value, len(val))
			i := 0
			for _, subV := range val {
				arr[i] = subV
				i += 1
			}
			return arr, true
		case map[string]value.Value:
			arr := make([]value.Value, len(val))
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
		case []value.Value:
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
		case map[string]value.Value:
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

func (c *Config) GetConfig(key string) (Config, bool) {
	if v, ok := c.GetTable(key); ok {
		conf := NewConfig()
		FlatConfig(v, &conf, "")
		conf.reloadCache()
		return conf, true
	}
	return NewConfig(), false
}

func (c *Config) GetConfigArray(key string) ([]Config, bool) {
	if v, ok := c.GetArray(key); ok {
		res := make([]Config, 0)
		for _, item := range v {
			switch m := item.(type) {
			case map[string]value.Value:
				conf := NewConfig()
				FlatConfig(m, &conf, "")
				conf.reloadCache()
				res = append(res, conf)
			case map[string]any:
				conf := NewConfig()
				FlatConfig(m, &conf, "")
				conf.reloadCache()
				res = append(res, conf)
			}
		}
		return res, true
	}
	return nil, false
}

func FlatConfigToValue(config *Config, key string, isModify bool, obj value.Value) value.Value {
	allCache := config.cache
	res := make(map[string]value.Value)
	arr := make([]string, 0)
	for k, v := range allCache {
		if k == key {
			if val, ok := v.(string); ok {
				if isModify {
					val = utils.Format(val, obj, 0)
				}
				if strings.HasPrefix(val, "{") && strings.HasSuffix(val, "}") {
					if cache, err := utils.JsonToMap(val); err == nil {
						return cache
					}
				} else if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
					if cache, err := utils.JsonToArray(val); err == nil {
						return cache
					}
				}
				return val
			}
			return v
		} else if key == "" || strings.HasPrefix(k, key) {
			nextKey := strings.TrimPrefix(k, key)
			if strings.HasPrefix(nextKey, "[") {
				subKey := nextKey[1:(strings.Index(nextKey, "]"))]
				if _, ok := res[subKey]; !ok {
					res[subKey] = FlatConfigToValue(config, key+"["+subKey+"]", isModify, obj)
					arr = append(arr, subKey)
				}
			} else {
				subKey := utils.IfThenElseString(strings.HasPrefix(nextKey, "."), nextKey[1:], nextKey)
				indexObj := strings.Index(subKey, ".")
				indexArr := strings.Index(subKey, "[")
				if indexObj == -1 && indexArr > -1 {
					subKey = subKey[:(indexArr)]
				} else if indexObj > -1 && indexArr == -1 {
					subKey = subKey[:(indexObj)]
				} else if indexObj > -1 && indexArr > -1 {
					subKey = subKey[:(utils.IfThenElseInt(indexObj < indexArr, indexObj, indexArr))]
				}
				res[subKey] = FlatConfigToValue(config, utils.IfThenElseString(key == "", subKey, key+"."+subKey), isModify, obj)
			}
		}
	}
	if len(arr) > 0 {
		sort.Strings(arr)
		result := make([]value.Value, 0)
		for _, v := range arr {
			if val, ok := res[v]; ok {
				result = append(result, val)
			}
		}
		return result

	}
	return res
}

func FlatConfig(src value.Value, config *Config, k string) {
	dest := config.cache
	switch v := src.(type) {
	case map[string]any:
		for subK, subV := range v {
			FlatConfig(subV, config, utils.IfThenElseString(k == "", subK, k+"."+subK))
		}
	case map[string]value.Value:
		for subK, subV := range v {
			FlatConfig(subV, config, utils.IfThenElseString(k == "", subK, k+"."+subK))
		}
	case map[string]string:
		for subK, subV := range v {
			FlatConfig(subV, config, utils.IfThenElseString(k == "", subK, k+"."+subK))
		}
	case map[string]int:
		for subK, subV := range v {
			FlatConfig(subV, config, utils.IfThenElseString(k == "", subK, k+"."+subK))
		}
	case map[string]bool:
		for subK, subV := range v {
			FlatConfig(subV, config, utils.IfThenElseString(k == "", subK, k+"."+subK))
		}
	case map[string]float64:
		for subK, subV := range v {
			FlatConfig(subV, config, utils.IfThenElseString(k == "", subK, k+"."+subK))
		}
	case []string:
		if k != "" {
			arr := make([]string, 0)
			for key := range dest {
				if strings.HasPrefix(key, k) {
					if slices.Contains(arr, key) {
						continue
					}
					arr = append(arr, key)
				}
			}
			for _, key := range arr {
				delete(dest, key)
			}
		}
		for i, subV := range v {
			FlatConfig(subV, config, utils.IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case []bool:
		if k != "" {
			arr := make([]string, 0)
			for key := range dest {
				if strings.HasPrefix(key, k) {
					if slices.Contains(arr, key) {
						continue
					}
					arr = append(arr, key)
				}
			}
			for _, key := range arr {
				delete(dest, key)
			}
		}
		for i, subV := range v {
			FlatConfig(subV, config, utils.IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case []int:
		if k != "" {
			arr := make([]string, 0)
			for key := range dest {
				if strings.HasPrefix(key, k) {
					if slices.Contains(arr, key) {
						continue
					}
					arr = append(arr, key)
				}
			}
			for _, key := range arr {
				delete(dest, key)
			}
		}
		for i, subV := range v {
			FlatConfig(subV, config, utils.IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case []float64:
		if k != "" {
			arr := make([]string, 0)
			for key := range dest {
				if strings.HasPrefix(key, k) {
					if slices.Contains(arr, key) {
						continue
					}
					arr = append(arr, key)
				}
			}
			for _, key := range arr {
				delete(dest, key)
			}
		}
		for i, subV := range v {
			FlatConfig(subV, config, utils.IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case []any:
		if k != "" {
			arr := make([]string, 0)
			for key := range dest {
				if strings.HasPrefix(key, k) {
					if slices.Contains(arr, key) {
						continue
					}
					arr = append(arr, key)
				}
			}
			for _, key := range arr {
				delete(dest, key)
			}
		}
		for i, subV := range v {
			FlatConfig(subV.(value.Value), config, utils.IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case []value.Value:
		if k != "" {
			arr := make([]string, 0)
			for key := range dest {
				if strings.HasPrefix(key, k) {
					if slices.Contains(arr, key) {
						continue
					}
					arr = append(arr, key)
				}
			}
			for _, key := range arr {
				delete(dest, key)
			}
		}
		for i, subV := range v {
			FlatConfig(subV, config, utils.IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case string:
		if strings.HasPrefix(v, "{") && strings.HasSuffix(v, "}") {
			if cache, err := utils.JsonToMap(v); err == nil {
				FlatConfig(cache, config, k)
			} else {
				dest[k] = v
				return
			}
		} else if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
			if cache, err := utils.JsonToArray(v); err == nil {
				FlatConfig(cache, config, k)
			} else {
				dest[k] = v
				return
			}
		} else {
			dest[k] = v
		}
	default:
		dest[k] = v
	}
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
	cache := make(map[string]value.Value)
	if err := yaml.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	FlatConfig(cache, c, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadYaml(path string) error {
	cache := make(map[string]value.Value)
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
	FlatConfig(cache, c, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadTomlString(data string) error {
	cache := make(map[string]value.Value)
	if err := toml.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	FlatConfig(cache, c, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadToml(path string) error {
	cache := make(map[string]value.Value)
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
	FlatConfig(cache, c, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadJsonString(data string) error {
	cache := make(map[string]value.Value)
	if err := json.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	FlatConfig(cache, c, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadJSON(path string) error {
	cache := make(map[string]value.Value)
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
	FlatConfig(cache, c, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadPropertiesString(data string) error {
	config := make(map[string]value.Value)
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
	FlatConfig(config, c, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadProperties(path string) error {
	config := make(map[string]value.Value)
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
	FlatConfig(config, c, "")
	c.reloadCache()
	return nil
}

func (c *Config) LoadEnv(prefix string) error {
	cache := make(map[string]value.Value)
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
	FlatConfig(cache, c, "")
	c.cache["tmp"] = os.TempDir()
	FlatConfig(env, c, "global.env")
	c.reloadCache()
	return nil
}

func (c *Config) LoadMap(data map[string]any) error {
	cache := make(map[string]value.Value, len(data))
	for k, v := range data {
		cache[k] = v
	}
	FlatConfig(cache, c, "")
	c.reloadCache()
	return nil
}
