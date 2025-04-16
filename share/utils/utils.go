package utils

import (
	"encoding/json"
	"os"
	value "share/value"
	"strings"
	"text/template"
)

func IfThenElse(condition bool, a interface{}, b interface{}) interface{} {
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

func Format(s string, v interface{}, dept int) string {
	t, b := new(template.Template), new(strings.Builder)
	template.Must(t.Parse(s)).Execute(b, v)

	result := b.String()
	if result == "<no value>" {
		return s
	}
	if dept < 5 {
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
