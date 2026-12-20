// Package utils содержит общие утилиты для работы с данными, строками, сессиями и конфигурациями
// Предоставляет функции для условной логики, парсинга, валидации и преобразования данных
package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"text/template"
	"time"
	"unicode"

	"github.com/google/uuid"
	"kythe.io/kythe/go/util/datasize"
)

// IfThenElse возвращает одно из двух значений в зависимости от условия
// Универсальная функция для условного выбора значений любого типа
//
// Параметры:
//   - condition: Условие для проверки
//   - a: Значение, возвращаемое если condition == true
//   - b: Значение, возвращаемое если condition == false
//
// Возвращает:
//   - any: Выбранное значение
func IfThenElse(condition bool, a any, b any) any {
	if condition {
		return a
	}
	return b
}

// IfThenElseString возвращает одну из двух строк в зависимости от условия
// Специализированная версия IfThenElse для строк
//
// Параметры:
//   - condition: Условие для проверки
//   - a: Строка, возвращаемая если condition == true
//   - b: Строка, возвращаемая если condition == false
//
// Возвращает:
//   - string: Выбранная строка
func IfThenElseString(condition bool, a string, b string) string {
	if condition {
		return a
	}
	return b
}

// IfThenElseInt возвращает одно из двух целых чисел в зависимости от условия
// Специализированная версия IfThenElse для целых чисел
//
// Параметры:
//   - condition: Условие для проверки
//   - a: Число, возвращаемое если condition == true
//   - b: Число, возвращаемое если condition == false
//
// Возвращает:
//   - int: Выбранное число
func IfThenElseInt(condition bool, a int, b int) int {
	if condition {
		return a
	}
	return b
}

// Format форматирует строку с использованием Go template и данных
// Поддерживает рекурсивное форматирование с ограничением глубины
//
// Параметры:
//   - s: Строка-шаблон для форматирования
//   - v: Данные для подстановки в шаблон
//   - dept: Текущая глубина рекурсии (для предотвращения бесконечного цикла)
//
// Возвращает:
//   - string: Отформатированная строка
//
// Особенности:
//   - Использует Go template engine
//   - Поддерживает рекурсивное форматирование до 10 уровней
//   - Возвращает исходную строку если шаблон не может быть обработан
func Format(s string, v any, dept int) string {
	t, b := new(template.Template), new(strings.Builder)
	template.Must(t.Parse(s)).Execute(b, v)

	result := b.String()
	if result == "<no value>" {
		return s
	}
	if strings.Contains(result, "{{") && dept < 10 {
		return Format(result, v, dept+1)
	}

	return result
}

// KeyValue разбирает строку в формате "key=value" на ключ и значение
//
// Параметры:
//   - item: Строка в формате "key=value"
//
// Возвращает:
//   - key: Ключ (часть до знака равенства)
//   - val: Значение (часть после знака равенства)
func KeyValue(item string) (key, val string) {
	splits := strings.Split(item, "=")
	key = splits[0]
	val = splits[1]
	return
}

// Env возвращает все переменные окружения в виде map[string]string
//
// Возвращает:
//   - map[string]string: Карта переменных окружения
func Env() map[string]string {
	data := os.Environ()

	items := make(map[string]string)
	for _, item := range data {
		key, val := KeyValue(item)
		items[key] = val
	}

	return items
}

// JsonToMap парсит JSON строку в map[string]Value
//
// Параметры:
//   - jsonStr: JSON строка для парсинга
//
// Возвращает:
//   - map[string]Value: Результат парсинга
//   - error: Ошибка парсинга
func JsonToMap(jsonStr string) (map[string]Value, error) {
	var result map[string]Value
	err := json.Unmarshal([]byte(jsonStr), &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// JsonToArray парсит JSON строку в []Value
//
// Параметры:
//   - jsonStr: JSON строка для парсинга
//
// Возвращает:
//   - []Value: Результат парсинга
//   - error: Ошибка парсинга
func JsonToArray(jsonStr string) ([]Value, error) {
	var result []Value
	err := json.Unmarshal([]byte(jsonStr), &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// JsonToMapArray парсит JSON строку в []map[string]Value
//
// Параметры:
//   - jsonStr: JSON строка для парсинга
//
// Возвращает:
//   - []Value: Результат парсинга
//   - error: Ошибка парсинга
func JsonToMapArray(jsonStr string) ([]map[string]Value, error) {
	var result []map[string]Value
	err := json.Unmarshal([]byte(jsonStr), &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// EqualsIgnoreCase сравнивает две строки без учета регистра
//
// Параметры:
//   - str1: Первая строка для сравнения
//   - str2: Вторая строка для сравнения
//
// Возвращает:
//   - bool: true если строки равны без учета регистра
func EqualsIgnoreCase(str1 string, str2 string) bool {
	return strings.Compare(strings.ToLower(str1), strings.ToLower(str2)) == 0
}

// ParseDuration парсит строку в time.Duration с значением по умолчанию
//
// Параметры:
//   - duration: Строка для парсинга (например, "1h", "30m", "2s")
//   - defValue: Значение по умолчанию если парсинг не удался
//
// Возвращает:
//   - time.Duration: Результат парсинга или значение по умолчанию
func ParseDuration(duration string, defValue time.Duration) time.Duration {
	if duration == "" {
		return defValue
	}
	dur, err := time.ParseDuration(duration)
	if err != nil {
		return defValue
	}
	return dur
}

// ParseSize парсит строку размера в байты с значением по умолчанию
// Поддерживает форматы: "1KB", "2MB", "1GB" и т.д.
//
// Параметры:
//   - str: Строка размера для парсинга
//   - defValue: Значение по умолчанию если парсинг не удался
//
// Возвращает:
//   - int: Размер в байтах
func ParseSize(str string, defValue int) int {
	if str == "" {
		return defValue
	}
	size, err := datasize.Parse(str)
	if err != nil {
		return defValue
	}
	return int(size.Bytes())
}

// CreateSignByte создает HMAC-SHA256 подпись для UUID сессии
//
// Параметры:
//   - sessionId: UUID сессии для подписи
//   - key: Ключ для HMAC
//
// Возвращает:
//   - []byte: Бинарная подпись
func CreateSignByte(sessionId uuid.UUID, key []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(sessionId[:])
	return mac.Sum(nil)
}

// CreateSign создает HMAC-SHA256 подпись для UUID сессии в hex формате
//
// Параметры:
//   - sessionId: UUID сессии для подписи
//   - key: Ключ для HMAC
//
// Возвращает:
//   - string: Hex-представление подписи
func CreateSign(sessionId uuid.UUID, key []byte) string {
	return hex.EncodeToString(CreateSignByte(sessionId, key))
}

// ValidSession проверяет валидность подписи сессии
//
// Параметры:
//   - sessionId: UUID сессии для проверки
//   - oldSign: Hex-строка подписи для проверки
//   - key: Ключ для HMAC
//
// Возвращает:
//   - bool: true если подпись валидна
func ValidSession(sessionId uuid.UUID, oldSign string, key []byte) bool {
	hash, err := hex.DecodeString(oldSign)
	if err != nil {
		return false
	}
	return ValidSessionByte(sessionId, hash, key)
}

// ValidSessionByte проверяет валидность бинарной подписи сессии
//
// Параметры:
//   - sessionId: UUID сессии для проверки
//   - oldSign: Бинарная подпись для проверки
//   - key: Ключ для HMAC
//
// Возвращает:
//   - bool: true если подпись валидна
func ValidSessionByte(sessionId uuid.UUID, oldSign []byte, key []byte) bool {
	hash := CreateSignByte(sessionId, key)
	return hmac.Equal(hash, oldSign)
}

// IsASCII проверяет, содержит ли строка только ASCII символы
//
// Параметры:
//   - s: Строка для проверки
//
// Возвращает:
//   - bool: true если строка содержит только ASCII символы
func IsASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > unicode.MaxASCII {
			return false
		}
	}
	return true
}

// EscapeQuotes экранирует кавычки в строке для безопасного использования в JSON
//
// Параметры:
//   - s: Строка для экранирования
//
// Возвращает:
//   - string: Строка с экранированными кавычками
var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, "\\\"")

func EscapeQuotes(s string) string {
	return quoteEscaper.Replace(s)
}

// FlatMapValue преобразует вложенную структуру данных в плоскую карту
// Рекурсивно обходит структуры и создает ключи с dot notation и array notation
//
// Параметры:
//   - src: Исходное значение для преобразования
//   - dest: Целевая плоская карта
//   - k: Текущий префикс ключа
//
// Поддерживаемые типы:
//   - ValueMap, map[string]any, map[string]Value, map[string]string, map[string]int, map[string]bool, map[string]float64
//   - []string, []bool, []int, []float64, []any, []Value
//   - string (с автоматическим парсингом JSON)
//   - Любые другие типы (сохраняются как есть)
//
// Примеры преобразования:
//   - {"a": {"b": 1}} -> {"a.b": 1}
//   - {"a": [1, 2, 3]} -> {"a[0]": 1, "a[1]": 2, "a[2]": 3}
//   - {"a": "{\"b\": 1}"} -> {"a.b": 1} (JSON строка автоматически парсится)
func FlatMapValue(src Value, dest *ValueMap, k string) {
	switch v := src.(type) {
	case ValueMap:
		for subK, subV := range v.m {
			FlatMapValue(subV, dest, IfThenElseString(k == "", subK, k+"."+subK))
		}
	case map[string]any:
		for subK, subV := range v {
			FlatMapValue(subV, dest, IfThenElseString(k == "", subK, k+"."+subK))
		}
	case map[string]Value:
		for subK, subV := range v {
			FlatMapValue(subV, dest, IfThenElseString(k == "", subK, k+"."+subK))
		}
	case map[string]string:
		for subK, subV := range v {
			FlatMapValue(subV, dest, IfThenElseString(k == "", subK, k+"."+subK))
		}
	case map[string]int:
		for subK, subV := range v {
			FlatMapValue(subV, dest, IfThenElseString(k == "", subK, k+"."+subK))
		}
	case map[string]bool:
		for subK, subV := range v {
			FlatMapValue(subV, dest, IfThenElseString(k == "", subK, k+"."+subK))
		}
	case map[string]float64:
		for subK, subV := range v {
			FlatMapValue(subV, dest, IfThenElseString(k == "", subK, k+"."+subK))
		}
	case []string:
		if k != "" {
			arr := make([]string, 0)
			for key := range dest.m {
				if hasKeyPathPrefix(key, k) {
					if slices.Contains(arr, key) {
						continue
					}
					arr = append(arr, key)
				}
			}
			for _, key := range arr {
				delete(dest.m, key)
			}
		}
		for i, subV := range v {
			FlatMapValue(subV, dest, IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case []bool:
		if k != "" {
			arr := make([]string, 0)
			for key := range dest.m {
				if hasKeyPathPrefix(key, k) {
					if slices.Contains(arr, key) {
						continue
					}
					arr = append(arr, key)
				}
			}
			for _, key := range arr {
				delete(dest.m, key)
			}
		}
		for i, subV := range v {
			FlatMapValue(subV, dest, IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case []int:
		if k != "" {
			arr := make([]string, 0)
			for key := range dest.m {
				if hasKeyPathPrefix(key, k) {
					if slices.Contains(arr, key) {
						continue
					}
					arr = append(arr, key)
				}
			}
			for _, key := range arr {
				delete(dest.m, key)
			}
		}
		for i, subV := range v {
			FlatMapValue(subV, dest, IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case []float64:
		if k != "" {
			arr := make([]string, 0)
			for key := range dest.m {
				if hasKeyPathPrefix(key, k) {
					if slices.Contains(arr, key) {
						continue
					}
					arr = append(arr, key)
				}
			}
			for _, key := range arr {
				delete(dest.m, key)
			}
		}
		for i, subV := range v {
			FlatMapValue(subV, dest, IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case []any:
		if k != "" {
			arr := make([]string, 0)
			for key := range dest.m {
				if hasKeyPathPrefix(key, k) {
					if slices.Contains(arr, key) {
						continue
					}
					arr = append(arr, key)
				}
			}
			for _, key := range arr {
				delete(dest.m, key)
			}
		}
		for i, subV := range v {
			FlatMapValue(subV, dest, IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case []Value:
		if k != "" {
			arr := make([]string, 0)
			for key := range dest.m {
				if hasKeyPathPrefix(key, k) {
					if slices.Contains(arr, key) {
						continue
					}
					arr = append(arr, key)
				}
			}
			for _, key := range arr {
				delete(dest.m, key)
			}
		}
		for i, subV := range v {
			FlatMapValue(subV, dest, IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case string:
		// Автоматический парсинг JSON строк
		if strings.HasPrefix(v, "{") && strings.HasSuffix(v, "}") {
			if cache, err := JsonToMap(v); err == nil {
				FlatMapValue(cache, dest, k)
			} else {
				dest.m[k] = v
				return
			}
		} else if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
			if cache, err := JsonToArray(v); err == nil {
				FlatMapValue(cache, dest, k)
			} else {
				dest.m[k] = v
				return
			}
		} else {
			dest.m[k] = v
		}
	default:
		dest.m[k] = v
	}
}

// ключ узла совпадает с префиксом либо продолжается точкой или индексом массива
func hasKeyPathPrefix(key, prefix string) bool {
	if prefix == "" || key == prefix {
		return true
	}
	if !strings.HasPrefix(key, prefix) {
		return false
	}
	switch key[len(prefix)] {
	case '.', '[':
		return true
	default:
		return false
	}
}

// FlatMapToValue преобразует плоскую карту обратно в вложенную структуру
// Восстанавливает объекты и массивы из плоских ключей с dot notation и array notation
//
// Параметры:
//   - allCache: Исходная плоская карта
//   - key: Ключ для извлечения (пустая строка для корня)
//   - isModify: Флаг для применения форматирования к строкам
//   - obj: Объект для форматирования строк
//
// Возвращает:
//   - Value: Восстановленная структура данных
//
// Примеры преобразования:
//   - {"a.b": 1, "a.c": 2} -> {"a": {"b": 1, "c": 2}}
//   - {"a[0]": 1, "a[1]": 2, "a[2]": 3} -> {"a": [1, 2, 3]}
//   - {"a.b": 1, "b[0]": "x", "b[1]": "y"} -> {"a": {"b": 1}, "b": ["x", "y"]}
func FlatMapToValue(allCache *ValueMap, key string, isModify bool, obj Value) Value {
	if key != "" {
		if v, ok := allCache.m[key]; ok {
			if val, ok := v.(string); ok {
				if isModify {
					val = Format(val, obj, 0)
				}
				// Автоматический парсинг JSON строк
				if strings.HasPrefix(val, "{") && strings.HasSuffix(val, "}") {
					if cache, err := JsonToMap(val); err == nil {
						return cache
					}
				} else if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
					if cache, err := JsonToArray(val); err == nil {
						return cache
					}
				}
				return val
			}
			return v
		}
	}

	// Восстановление структуры из плоских ключей
	res := make(map[string]Value)
	arr := make([]string, 0)
	filter := NewValueMap()

	// Фильтруем ключи с нужным префиксом
	for k, v := range allCache.m {
		if hasKeyPathPrefix(k, key) {
			filter.m[k] = v
		}
	}

	// Обрабатываем каждый ключ
	for k := range filter.m {
		nextKey := strings.TrimPrefix(k, key)
		if strings.HasPrefix(nextKey, "[") {
			// Обработка массивов
			subKey := nextKey[1:(strings.Index(nextKey, "]"))]
			if _, ok := res[subKey]; !ok {
				res[subKey] = FlatMapToValue(filter, key+"["+subKey+"]", isModify, obj)
				arr = append(arr, subKey)
			}
		} else {
			// Обработка объектов
			subKey := IfThenElseString(strings.HasPrefix(nextKey, "."), nextKey[1:], nextKey)
			indexObj := strings.Index(subKey, ".")
			indexArr := strings.Index(subKey, "[")
			if indexObj > -1 && indexArr > -1 {
				subKey = subKey[:(IfThenElseInt(indexObj < indexArr, indexObj, indexArr))]
			} else if indexObj > -1 && indexArr == -1 {
				subKey = subKey[:(indexObj)]
			} else if indexObj == -1 && indexArr > -1 {
				subKey = subKey[:(indexArr)]
			}
			if _, ok := res[subKey]; !ok {
				res[subKey] = FlatMapToValue(filter, IfThenElseString(key == "", subKey, key+"."+subKey), isModify, obj)
			}
		}
	}

	// Если есть массивы, возвращаем отсортированный массив
	if len(arr) > 0 {
		sort.Slice(arr, func(i, j int) bool {
			ni, errI := strconv.Atoi(arr[i])
			nj, errJ := strconv.Atoi(arr[j])
			if errI == nil && errJ == nil {
				return ni < nj
			}
			return arr[i] < arr[j]
		})
		result := make([]Value, 0)
		for _, v := range arr {
			if val, ok := res[v]; ok {
				result = append(result, val)
			}
		}
		return result
	}

	return res
}
