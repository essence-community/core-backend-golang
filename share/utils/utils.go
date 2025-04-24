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
	"strings"
	"text/template"
	"time"
	"unicode"

	"github.com/google/uuid"
	"kythe.io/kythe/go/util/datasize"
)

func IfThenElse(condition bool, a any, b any) any {
	if condition {
		return a
	}
	return b
}

func IfThenElseString(condition bool, a string, b string) string {
	if condition {
		return a
	}
	return b
}

func IfThenElseInt(condition bool, a int, b int) int {
	if condition {
		return a
	}
	return b
}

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

func KeyValue(item string) (key, val string) {
	splits := strings.Split(item, "=")
	key = splits[0]
	val = splits[1]
	return
}

func Env() map[string]string {
	data := os.Environ()

	items := make(map[string]string)
	for _, item := range data {
		key, val := KeyValue(item)
		items[key] = val
	}

	return items
}

func JsonToMap(jsonStr string) (map[string]Value, error) {
	var result map[string]Value
	err := json.Unmarshal([]byte(jsonStr), &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func JsonToArray(jsonStr string) ([]Value, error) {
	var result []Value
	err := json.Unmarshal([]byte(jsonStr), &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func EqualsIgnoreCase(str1 string, str2 string) bool {
	return strings.Compare(strings.ToLower(str1), strings.ToLower(str2)) == 0
}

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

func CreateSignByte(sessionId uuid.UUID, key []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(sessionId[:])
	return mac.Sum(nil)
}

func CreateSign(sessionId uuid.UUID, key []byte) string {
	return hex.EncodeToString(CreateSignByte(sessionId, key))
}

func ValidSession(sessionId uuid.UUID, oldSign string, key []byte) bool {
	hash, err := hex.DecodeString(oldSign)
	if err != nil {
		return false
	}
	return ValidSessionByte(sessionId, hash, key)
}

func ValidSessionByte(sessionId uuid.UUID, oldSign []byte, key []byte) bool {
	hash := CreateSignByte(sessionId, key)
	return hmac.Equal(hash, oldSign)
}

func IsASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > unicode.MaxASCII {
			return false
		}
	}
	return true
}

var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, "\\\"")

func EscapeQuotes(s string) string {
	return quoteEscaper.Replace(s)
}

func FlatMapValue(src Value, dest ValueFlatMap, k string) {
	switch v := src.(type) {
	case ValueFlatMap:
		for subK, subV := range v {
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
			FlatMapValue(subV, dest, IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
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
			FlatMapValue(subV, dest, IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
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
			FlatMapValue(subV, dest, IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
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
			FlatMapValue(subV, dest, IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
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
			FlatMapValue(subV, dest, IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case []Value:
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
			FlatMapValue(subV, dest, IfThenElseString(k == "", "["+fmt.Sprint(i)+"]", k+"["+fmt.Sprint(i)+"]"))
		}
	case string:
		if strings.HasPrefix(v, "{") && strings.HasSuffix(v, "}") {
			if cache, err := JsonToMap(v); err == nil {
				FlatMapValue(cache, dest, k)
			} else {
				dest[k] = v
				return
			}
		} else if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
			if cache, err := JsonToArray(v); err == nil {
				FlatMapValue(cache, dest, k)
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

func FlatMapToValue(allCache ValueFlatMap, key string, isModify bool, obj Value) Value {
	res := make(map[string]Value)
	arr := make([]string, 0)
	for k, v := range allCache {
		if k == key {
			if val, ok := v.(string); ok {
				if isModify {
					val = Format(val, obj, 0)
				}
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
		} else if key == "" || strings.HasPrefix(k, key) {
			nextKey := strings.TrimPrefix(k, key)
			if strings.HasPrefix(nextKey, "[") {
				subKey := nextKey[1:(strings.Index(nextKey, "]"))]
				if _, ok := res[subKey]; !ok {
					res[subKey] = FlatMapToValue(allCache, key+"["+subKey+"]", isModify, obj)
					arr = append(arr, subKey)
				}
			} else {
				subKey := IfThenElseString(strings.HasPrefix(nextKey, "."), nextKey[1:], nextKey)
				indexObj := strings.Index(subKey, ".")
				indexArr := strings.Index(subKey, "[")
				if indexObj == -1 && indexArr > -1 {
					subKey = subKey[:(indexArr)]
				} else if indexObj > -1 && indexArr == -1 {
					subKey = subKey[:(indexObj)]
				} else if indexObj > -1 && indexArr > -1 {
					subKey = subKey[:(IfThenElseInt(indexObj < indexArr, indexObj, indexArr))]
				}
				res[subKey] = FlatMapToValue(allCache, IfThenElseString(key == "", subKey, key+"."+subKey), isModify, obj)
			}
		}
	}
	if len(arr) > 0 {
		sort.Strings(arr)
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
