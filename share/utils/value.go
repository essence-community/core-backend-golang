// Package utils содержит утилиты для работы с значениями и плоскими картами
// Предоставляет функции для преобразования типов, загрузки конфигураций и работы с данными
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
	"go.uber.org/zap"
	yaml "gopkg.in/yaml.v3"
)

// Value представляет универсальный тип для хранения любых значений
type Value any

// ValueMap представляет плоскую карту ключ-значение
// Используется для хранения конфигураций и данных в плоском формате
type ValueMap struct {
	m                   map[string]Value // плоский формат
	c                   map[string]Value // древовидный формат
	isDisabledFormatted bool             // флаг, указывающий, что данные уже отформатированы
}

// ValueTime представляет время с настраиваемым форматом и временной зоной
// Поддерживает кастомную сериализацию в JSON
type ValueTime struct {
	time.Time
	Format   string         // Формат для сериализации времени
	Location *time.Location // Временная зона
}

// NewValueMap создает новый экземпляр ValueMap
//
// Возвращает:
//   - *ValueMap: Новый экземпляр плоской карты
func NewValueMap() *ValueMap {
	res := ValueMap{
		m:                   make(map[string]Value),
		c:                   make(map[string]Value),
		isDisabledFormatted: false,
	}
	return &res
}

// NewValueMapWithData создает новый экземпляр ValueMap
//
// Параметры:
//   - data: Карта с ключами и значениями для установки
//
// Возвращает:
//   - *ValueMap: Новый экземпляр плоской карты
func NewValueMapWithData(data map[string]Value) *ValueMap {
	res := NewValueMap()
	res.SetAll(data)
	return res
}

// NewValueMapWithData создает новый экземпляр ValueMap
//
// Параметры:
//   - data: Карта с ключами и значениями для установки
//
// Возвращает:
//   - *ValueMap: Новый экземпляр плоской карты
func NewValueMapWithAnyData(data map[string]any) *ValueMap {
	res := NewValueMap()
	res.LoadMap(data)
	return res
}

// NewValueMapDisabledFormatted создает новый экземпляр ValueMap
//
// Возвращает:
//   - *ValueMap: Новый экземпляр плоской карты
func NewValueMapDisabledFormatted() *ValueMap {
	res := ValueMap{
		m:                   make(map[string]Value),
		c:                   make(map[string]Value),
		isDisabledFormatted: true,
	}
	return &res
}

// NewValueMapDisabledFormattedWithData создает новый экземпляр ValueMap
//
// Параметры:
//   - data: Карта с ключами и значениями для установки
//
// Возвращает:
//   - *ValueMap: Новый экземпляр плоской карты
func NewValueMapDisabledFormattedWithData(data map[string]Value) *ValueMap {
	res := NewValueMapDisabledFormatted()
	res.SetAll(data)
	return res
}

// NewValueMapDisabledFormattedWithAnyData создает новый экземпляр ValueMap
//
// Параметры:
//   - data: Карта с ключами и значениями для установки
//
// Возвращает:
//   - *ValueMap: Новый экземпляр плоской карты
func NewValueMapDisabledFormattedWithAnyData(data map[string]any) *ValueMap {
	res := NewValueMapDisabledFormatted()
	res.LoadMap(data)
	return res
}

// MarshalJSON реализует json.Marshaler для ValueTime
// Сериализует время в указанном формате с учетом временной зоны
//
// Возвращает:
//   - []byte: JSON представление времени
//   - error: Ошибка сериализации
func (r ValueTime) MarshalJSON() ([]byte, error) {
	// Шаг 1. Форматируем время в указанном формате с учетом временной зоны
	formatted := r.Time.In(r.Location).Format(r.Format)

	// Шаг 2. Сериализуем отформатированную строку в JSON
	return json.Marshal(formatted)
}

// UnmarshalJSON реализует json.Unmarshaler для ValueTime
// Десериализует JSON строку в время с учетом указанного формата
//
// Параметры:
//   - b: JSON байты для десериализации
//
// Возвращает:
//   - error: Ошибка десериализации
func (d *ValueTime) UnmarshalJSON(b []byte) error {
	// 1. Десериализуем JSON в строку
	var s string
	err := json.Unmarshal(b, &s)
	if err != nil {
		return fmt.Errorf("failed to unmarshal to a string: %w", err)
	}

	// 2. Парсим строку в указанном формате
	t, err := time.Parse(d.Format, s)
	if err != nil {
		return fmt.Errorf("failed to parse time: %w", err)
	}

	// 3. Присваиваем полученное время
	d.Time = t

	return nil
}

// SetDisabledFormatted устанавливает флаг, указывающий, что данные уже отформатированы
//
// Параметры:
//   - isDisabledFormatted: Флаг, указывающий, что данные уже отформатированы
func (c *ValueMap) SetDisabledFormatted(isDisabledFormatted bool) {
	c.isDisabledFormatted = isDisabledFormatted
	if !isDisabledFormatted {
		c.reloadCache()
	}
}

// Get извлекает значение из плоской карты по ключу
// Поддерживает вложенные ключи через dot notation и автоматическое преобразование JSON строк
//
// Параметры:
//   - key: Ключ для поиска (поддерживает dot notation)
//
// Возвращает:
//   - Value: Найденное значение
//   - bool: Флаг существования ключа
//
// Особенности:
//   - Автоматически преобразует JSON строки в объекты/массивы
//   - Поддерживает поиск вложенных ключей
func (c *ValueMap) Get(key string) (Value, bool) {
	if v, ok := c.m[key]; ok {
		// Автоматическое преобразование JSON строк в объекты/массивы
		if val, ok := v.(string); ok {
			if !c.isDisabledFormatted &&
				strings.Contains(val, "{{") &&
				strings.Contains(val, "}}") {
				val = Format(val, c.c, 0)
				v = val
			}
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

	// Проверяем наличие вложенных ключей с этим префиксом
	isExists := false
	for k := range c.m {
		if strings.HasPrefix(k, key+".") || strings.HasPrefix(k, key+"[") {
			isExists = true
			break
		}
	}
	if isExists {
		return FlatMapToValue(c, key, !c.isDisabledFormatted, c.c), true
	}
	return nil, false
}

// Set устанавливает значение в плоской карте по ключу
//
// Параметры:
//   - key: Ключ для установки
//   - value: Значение для установки
func (c *ValueMap) Set(key string, value Value) {
	FlatMapValue(value, c, key)
	c.reloadCache()
}

// GetAll возвращает копию всех данных в формате плоской карты
//
// Возвращает:
//   - ValueMap: Копия всех данных
func (c *ValueMap) GetAll() (res *ValueMap) {
	res = NewValueMap()
	buf, err := json.Marshal(c.m)
	if err != nil {
		return
	}
	data := make(map[string]Value)
	err = json.Unmarshal(buf, &data)
	if err != nil {
		return
	}
	res.SetAll(data)
	return
}

// GetAllTree возвращает копию всех данных в древовидном формате
//
// Возвращает:
//   - map[string]Value: Копия данных в древовидном формате
func (c *ValueMap) GetAllTree() (res map[string]Value) {
	res = make(map[string]Value)
	buf, err := json.Marshal(c.c)
	if err != nil {
		return
	}
	err = json.Unmarshal(buf, &res)
	if err != nil {
		return
	}
	return res
}

// GetAllJson возвращает все данные в виде JSON строки в плоском формате
//
// Возвращает:
//   - string: JSON строка с данными
func (c *ValueMap) GetAllJson() string {
	if buf, err := json.Marshal(c.m); err == nil {
		return string(buf)
	}
	return "{}"
}

// GetAllTreeJson возвращает все данные в виде JSON строки в древовидном формате
//
// Возвращает:
//   - string: JSON строка с данными в древовидном формате
func (c *ValueMap) GetAllTreeJson() string {
	if buf, err := json.Marshal(c.c); err == nil {
		return string(buf)
	}
	return "{}"
}

// SetAll устанавливает несколько значений из карты
//
// Параметры:
//   - cache: Карта с ключами и значениями для установки
func (c *ValueMap) SetAll(cache map[string]Value) {
	FlatMapValue(cache, c, "")
	c.reloadCache()
}

// GetString извлекает значение как строку с автоматическим преобразованием типов
//
// Параметры:
//   - key: Ключ для поиска
//
// Возвращает:
//   - string: Строковое значение
//   - bool: Флаг существования ключа
//
// Поддерживаемые преобразования:
//   - string -> string
//   - int -> string (strconv.Itoa)
//   - float64 -> string (strconv.FormatFloat)
//   - bool -> string ("true"/"false")
//   - []byte -> string
//   - map -> JSON string
//   - slice -> JSON string
func (c *ValueMap) GetString(key string) (string, bool) {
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

// GetByte извлекает значение как срез байтов с автоматическим преобразованием типов
//
// Параметры:
//   - key: Ключ для поиска
//
// Возвращает:
//   - []byte: Срез байтов
//   - bool: Флаг существования ключа
func (c *ValueMap) GetByte(key string) ([]byte, bool) {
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
			return []byte{}, true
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

// GetInt извлекает значение как целое число с автоматическим преобразованием типов
//
// Параметры:
//   - key: Ключ для поиска
//
// Возвращает:
//   - int: Целое число
//   - bool: Флаг существования ключа
//
// Поддерживаемые преобразования:
//   - string -> int (strconv.Atoi)
//   - int -> int
//   - float64 -> int (truncation)
func (c *ValueMap) GetInt(key string) (int, bool) {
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
		case nil:
			return 0, true
		case []byte:
			return int(val[0]), true
		case bool:
			if val {
				return 1, true
			} else {
				return 0, true
			}
		}
	}
	return 0, false
}

// GetBool извлекает значение как булево значение с автоматическим преобразованием типов
//
// Параметры:
//   - key: Ключ для поиска
//
// Возвращает:
//   - bool: Булево значение
//   - bool: Флаг существования ключа
//
// Поддерживаемые преобразования:
//   - string -> bool (strconv.ParseBool)
//   - int/float64 -> bool (1=true, 0=false)
//   - bool -> bool
func (c *ValueMap) GetBool(key string) (bool, bool) {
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
		case nil:
			return false, true
		case []byte:
			return val[0] == 't', true
		}
	}
	return false, false
}

// GetTable извлекает значение как map[string]Value с автоматическим преобразованием типов
//
// Параметры:
//   - key: Ключ для поиска
//
// Возвращает:
//   - map[string]Value: Map значений
//   - bool: Флаг существования ключа
//
// Поддерживаемые преобразования:
//   - map[string]Value -> map[string]Value
//   - map[string]any -> map[string]Value
//   - string -> JSON map
func (c *ValueMap) GetTable(key string) (map[string]Value, bool) {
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
		case nil:
			return nil, false
		case []byte:
			if m, err := JsonToMap(string(val)); err == nil {
				return m, true
			}
		}
	}
	return nil, false
}

// GetTableArray извлекает значение как срез maps с автоматическим преобразованием типов
//
// Параметры:
//   - key: Ключ для поиска
//
// Возвращает:
//   - []map[string]Value: Срез maps
//   - bool: Флаг существования ключа
//
// Поддерживаемые преобразования:
//   - []map[string]Value -> []map[string]Value
//   - []map[string]any -> []map[string]Value
//   - string -> JSON array of maps
func (c *ValueMap) GetTableArray(key string) ([]map[string]Value, bool) {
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
		case nil:
			return nil, false
		case []byte:
			if m, err := JsonToMapArray(string(val)); err == nil {
				return m, true
			}
		}
	}
	return nil, false
}

// GetArray извлекает значение как срез Value с автоматическим преобразованием типов
//
// Параметры:
//   - key: Ключ для поиска
//
// Возвращает:
//   - []Value: Срез значений
//   - bool: Флаг существования ключа
//
// Поддерживаемые преобразования:
//   - []Value -> []Value
//   - []any -> []Value
//   - string -> JSON array или map (преобразуется в массив значений)
//   - map -> массив значений
func (c *ValueMap) GetArray(key string) ([]Value, bool) {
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
			} else {
				res := make([]Value, 1)
				res[0] = val
				return res, false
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

// GetFloat извлекает значение как float64 с автоматическим преобразованием типов
//
// Параметры:
//   - key: Ключ для поиска
//
// Возвращает:
//   - float64: Число с плавающей точкой
//   - bool: Флаг существования ключа
//
// Поддерживаемые преобразования:
//   - string -> float64 (strconv.ParseFloat)
//   - int -> float64
//   - float64 -> float64
func (c *ValueMap) GetFloat(key string) (float64, bool) {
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
		case nil:
			return 0, true
		case []byte:
			return float64(val[0]), true
		case bool:
			if val {
				return 1, true
			} else {
				return 0, true
			}
		}
	}
	return 0, false
}

// GetStringArray извлекает значение как срез строк с автоматическим преобразованием типов
//
// Параметры:
//   - key: Ключ для поиска
//
// Возвращает:
//   - []string: Срез строк
//   - bool: Флаг существования ключа
//
// Поддерживаемые преобразования:
//   - []string -> []string
//   - []any/[]Value -> []string (с преобразованием элементов)
//   - string -> JSON array или comma-separated string
//   - map -> массив ключей
func (c *ValueMap) GetStringArray(key string) ([]string, bool) {
	if v, ok := c.Get(key); ok {
		switch val := v.(type) {
		case []string:
			return val, true
		case []any:
			res := make([]string, 0)
			for _, v := range val {
				if str, ok := v.(string); ok {
					res = append(res, str)
				} else {
					res = append(res, fmt.Sprintf("%v", v))
				}
			}
			return res, true
		case []Value:
			res := make([]string, 0)
			for _, v := range val {
				if str, ok := v.(string); ok {
					res = append(res, str)
				} else {
					res = append(res, fmt.Sprintf("%v", v))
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

// GetValueMap извлекает значение как новый ValueMap
//
// Параметры:
//   - key: Ключ для поиска
//
// Возвращает:
//   - *ValueMap: Новый экземпляр ValueMap
//   - bool: Флаг существования ключа
func (c *ValueMap) GetValueMap(key string) (*ValueMap, bool) {
	if v, ok := c.GetTable(key); ok {
		conf := NewValueMapDisabledFormatted()
		conf.SetAll(v)
		return conf, true
	}
	return nil, false
}

// GetValueMapArray извлекает значение как срез ValueMap
//
// Параметры:
//   - key: Ключ для поиска
//
// Возвращает:
//   - []*ValueMap: Срез ValueMap
//   - bool: Флаг существования ключа
func (c *ValueMap) GetValueMapArray(key string) ([]*ValueMap, bool) {
	if v, ok := c.GetArray(key); ok {
		res := make([]*ValueMap, 0)
		for _, item := range v {
			switch m := item.(type) {
			case map[string]Value:
				conf := NewValueMapDisabledFormatted()
				conf.SetAll(m)
				res = append(res, conf)
			case map[string]any:
				conf := NewValueMapDisabledFormatted()
				conf.LoadMap(m)
				res = append(res, conf)
			}
		}
		return res, true
	}
	return nil, false
}

// GetValueToAny извлекает значение как any с автоматическим преобразованием типов
//
// Параметры:
//   - key: Ключ для поиска
//   - obj: Объект для преобразования
//
// Возвращает:
//   - bool: Флаг успешности преобразования
func (c *ValueMap) GetValueToAny(key string, obj any) bool {
	if v, ok := c.Get(key); ok {
		buf, err := json.Marshal(v)
		if err != nil {
			zap.L().Log(TraceLevel, "GetValueToAny", zap.Any("value", v), zap.Error(err))
			return false
		}
		err = json.Unmarshal(buf, obj)
		if err != nil {
			zap.L().Log(TraceLevel, "GetValueToAny", zap.Any("value", v), zap.Error(err))
			return false
		}
		return true
	}
	return false
}

// LoadFile загружает данные из файла на основе его расширения
//
// Параметры:
//   - path: Путь к файлу
//
// Возвращает:
//   - error: Ошибка загрузки
//
// Поддерживаемые форматы:
//   - .yaml/.yml -> YAML
//   - .json -> JSON
//   - .toml -> TOML
//   - .properties -> Properties
func (c *ValueMap) LoadFile(path string) error {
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

// LoadYamlString загружает данные из YAML строки
//
// Параметры:
//   - data: YAML строка для парсинга
//
// Возвращает:
//   - error: Ошибка парсинга
func (c *ValueMap) LoadYamlString(data string) error {
	cache := make(map[string]Value)
	if err := yaml.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	FlatMapValue(cache, c, "")
	c.reloadCache()
	return nil
}

// LoadYaml загружает данные из YAML файла
//
// Параметры:
//   - path: Путь к YAML файлу
//
// Возвращает:
//   - error: Ошибка загрузки
func (c *ValueMap) LoadYaml(path string) error {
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
	FlatMapValue(cache, c, "")
	c.reloadCache()
	return nil
}

// LoadTomlString загружает данные из TOML строки
//
// Параметры:
//   - data: TOML строка для парсинга
//
// Возвращает:
//   - error: Ошибка парсинга
func (c *ValueMap) LoadTomlString(data string) error {
	cache := make(map[string]Value)
	if err := toml.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	FlatMapValue(cache, c, "")
	c.reloadCache()
	return nil
}

// LoadToml загружает данные из TOML файла
//
// Параметры:
//   - path: Путь к TOML файлу
//
// Возвращает:
//   - error: Ошибка загрузки
func (c *ValueMap) LoadToml(path string) error {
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
	FlatMapValue(cache, c, "")
	c.reloadCache()
	return nil
}

// LoadJsonString загружает данные из JSON строки
//
// Параметры:
//   - data: JSON строка для парсинга
//
// Возвращает:
//   - error: Ошибка парсинга
func (c *ValueMap) LoadJsonString(data string) error {
	cache := make(map[string]Value)
	if err := json.Unmarshal([]byte(data), &cache); err != nil {
		return err
	}
	FlatMapValue(cache, c, "")
	c.reloadCache()
	return nil
}

// LoadJSON загружает данные из JSON файла
//
// Параметры:
//   - path: Путь к JSON файлу
//
// Возвращает:
//   - error: Ошибка загрузки
func (c *ValueMap) LoadJSON(path string) error {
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
	FlatMapValue(cache, c, "")
	c.reloadCache()
	return nil
}

// LoadPropertiesString загружает данные из строки в формате properties
//
// Параметры:
//   - data: Строка в формате properties
//
// Возвращает:
//   - error: Ошибка парсинга
//
// Формат: key=value, по одному на строку
func (c *ValueMap) LoadPropertiesString(data string) error {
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
	FlatMapValue(config, c, "")
	c.reloadCache()
	return nil
}

// LoadProperties загружает данные из файла properties
//
// Параметры:
//   - path: Путь к файлу properties
//
// Возвращает:
//   - error: Ошибка загрузки
//
// Формат: key=value, по одному на строку
func (c *ValueMap) LoadProperties(path string) error {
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
	FlatMapValue(config, c, "")
	c.reloadCache()
	return nil
}

// LoadEnv загружает переменные окружения с указанным префиксом
//
// Параметры:
//   - prefix: Префикс для фильтрации переменных окружения
//
// Возвращает:
//   - error: Ошибка загрузки
//
// Особенности:
//   - Преобразует имена переменных в нижний регистр
//   - Заменяет подчеркивания на точки
//   - Добавляет временную директорию в tmp
//   - Добавляет все переменные окружения в global.env
func (c *ValueMap) LoadEnv(prefix string) error {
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
	FlatMapValue(cache, c, "")
	c.c["tmp"] = os.TempDir()
	FlatMapValue(env, c, "global.env")
	c.reloadCache()
	return nil
}

// LoadMap загружает данные из map[string]any
//
// Параметры:
//   - data: Map с данными для загрузки
//
// Возвращает:
//   - error: Ошибка загрузки
func (c *ValueMap) LoadMap(data map[string]any) error {
	cache := make(map[string]Value, len(data))
	for k, v := range data {
		cache[k] = v
	}
	FlatMapValue(cache, c, "")
	c.reloadCache()
	return nil
}

// reloadCache перестраивает tree cache из flat cache при изменении конфигурации
//
// Этот метод вызывается автоматически при изменении конфигурации для поддержания
// синхронизации между плоским и древовидным представлениями данных
func (c *ValueMap) reloadCache() {
	if c.isDisabledFormatted {
		return
	}
	v := FlatMapToValue(c, "", false, c.c)
	switch val := v.(type) {
	case map[string]any:
		newMap := make(map[string]Value, len(val))
		for subK, subV := range val {
			newMap[subK] = subV
		}
		c.c = newMap
	case map[string]Value:
		c.c = val
	}
}
