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
	sync.Mutex
	sync.Once
	cache map[string]value.Value
}

var globalConfig = NewConfig()

func NewConfig() Config {
	return Config{
		cache: make(map[string]value.Value),
	}
}

func GetConfig() *Config {
	globalConfig.Lock()
	defer globalConfig.Unlock()
	return &globalConfig
}

func (c *Config) Get(key string) (value.Value, bool) {
	if v, ok := c.cache[key]; ok {
		if val, ok := v.(string); ok {
			v = utils.Format(val, FlatConfigToValue(c, "", false), 0)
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
		return FlatConfigToValue(c, key, true), true
	}
	return nil, false
}

func (c *Config) Set(key string, value value.Value) {
	c.Lock()
	defer c.Unlock()
	if _, ok := c.cache[key]; ok {
		c.cache[key] = value
	} else {
		c.cache[key] = value
	}
}

func (c *Config) GetAll() map[string]value.Value {
	return c.cache
}

func (c *Config) SetAll(cache map[string]value.Value) {
	c.Lock()
	defer c.Unlock()
	for k, v := range cache {
		if _, ok := c.cache[k]; ok {
			c.cache[k] = v
		} else {
			c.cache[k] = v
		}
	}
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
		case map[string]value.Value, map[string]interface{}:
			if str, err := json.Marshal(val); err == nil {
				return string(str), true
			}
		case []value.Value, []interface{}:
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

func (c *Config) GetInt(key string) (int, bool) {
	if v, ok := c.Get(key); ok {
		if str, ok := v.(string); ok {
			if i, err := strconv.Atoi(str); err == nil {
				return i, true
			}
		}
		if i, ok := v.(int); ok {
			return i, true
		}
		if i, ok := v.(float64); ok {
			return int(i), true
		}
	}
	return 0, false
}
func (c *Config) GetBool(key string) (bool, bool) {
	if v, ok := c.Get(key); ok {
		if str, ok := v.(string); ok {
			if b, err := strconv.ParseBool(str); err == nil {
				return b, true
			}
		}
		if i, ok := v.(int); ok {
			if i == 1 {
				return true, true
			} else if i == 0 {
				return false, true
			}
		}
		if i, ok := v.(float64); ok {
			if i == 1 {
				return true, true
			} else if i == 0 {
				return false, true
			}
		}
		if b, ok := v.(bool); ok {
			return b, true
		}
	}
	return false, false
}

func (c *Config) GetTable(key string) (map[string]value.Value, bool) {
	if v, ok := c.Get(key); ok {
		if m, ok := v.(map[string]value.Value); ok {
			return m, true
		}
		if m, ok := v.(map[string]interface{}); ok {
			res := make(map[string]value.Value)
			for k, v := range m {
				res[k] = v
			}
			return res, true
		}
		if str, ok := v.(string); ok {
			if m, err := utils.JsonToMap(str); err == nil {
				return m, true
			}
		}
	}
	return nil, false
}

func (c *Config) GetArray(key string) ([]value.Value, bool) {
	if v, ok := c.Get(key); ok {
		if arr, ok := v.([]value.Value); ok {
			return arr, true
		}
		if arr, ok := v.([]interface{}); ok {
			res := make([]value.Value, 0)
			for _, v := range arr {
				res = append(res, v)
			}
			return res, true
		}
		if str, ok := v.(string); ok {
			if arr, err := utils.JsonToArray(str); err == nil {
				return arr, true
			}
		}
	}
	return nil, false
}

func FlatConfigToValue(config *Config, key string, isModify bool) value.Value {
	allCache := config.cache
	res := make(map[string]value.Value)
	arr := make([]string, 0)
	for k, v := range allCache {
		if k == key {
			if val, ok := v.(string); ok {
				if isModify {
					val = utils.Format(val, FlatConfigToValue(config, "", false), 0)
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
					res[subKey] = FlatConfigToValue(config, key+"["+subKey+"]", isModify)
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
				res[subKey] = FlatConfigToValue(config, utils.IfThenElseString(key == "", subKey, key+"."+subKey), isModify)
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
	case map[string]interface{}:
		for subK, subV := range v {
			FlatConfig(subV.(value.Value), config, utils.IfThenElseString(k == "", subK, k+"."+subK))
		}
	case map[string]value.Value:
		for subK, subV := range v {
			FlatConfig(subV.(value.Value), config, utils.IfThenElseString(k == "", subK, k+"."+subK))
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
	case []interface{}:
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
			FlatConfig(subV.(value.Value), config, utils.IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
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
	c.Lock()
	defer c.Unlock()
	cache := make(map[string]value.Value)
	if err := yaml.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	FlatConfig(cache, c, "")
	return nil
}

func (c *Config) LoadYaml(path string) error {
	c.Lock()
	defer c.Unlock()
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
	return nil
}

func (c *Config) LoadTomlString(data string) error {
	c.Lock()
	defer c.Unlock()
	cache := make(map[string]value.Value)
	if err := toml.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	FlatConfig(cache, c, "")
	return nil
}

func (c *Config) LoadToml(path string) error {
	c.Lock()
	defer c.Unlock()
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
	return nil
}

func (c *Config) LoadJsonString(data string) error {
	c.Lock()
	defer c.Unlock()
	cache := make(map[string]value.Value)
	if err := json.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	FlatConfig(cache, c, "")
	return nil
}

func (c *Config) LoadJSON(path string) error {
	c.Lock()
	defer c.Unlock()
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
	return nil
}

func (c *Config) LoadPropertiesString(data string) error {
	c.Lock()
	defer c.Unlock()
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
	return nil
}

func (c *Config) LoadProperties(path string) error {
	c.Lock()
	defer c.Unlock()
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
	return nil
}

func (c *Config) LoadEnv(prefix string) error {
	c.Lock()
	defer c.Unlock()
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
	return nil
}
