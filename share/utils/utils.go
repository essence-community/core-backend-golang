package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	value "share/value"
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

func JsonToMap(jsonStr string) (map[string]value.Value, error) {
	var result map[string]value.Value
	err := json.Unmarshal([]byte(jsonStr), &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func JsonToArray(jsonStr string) ([]value.Value, error) {
	var result []value.Value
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
