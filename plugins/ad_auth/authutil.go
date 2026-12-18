package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

func splitAuth(header string) (string, string) {
	header = strings.TrimSpace(header)
	scheme, value, ok := strings.Cut(header, " ")
	if !ok {
		return strings.ToLower(scheme), ""
	}
	return strings.ToLower(scheme), strings.TrimSpace(value)
}

func basicCreds(payload string) (string, string, bool) {
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", "", false
	}
	login, password, ok := strings.Cut(string(raw), ":")
	if !ok {
		return "", "", false
	}
	return login, password, true
}

func actionList(v any) []string {
	switch t := v.(type) {
	case []string:
		return append([]string{}, t...)
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			out = append(out, fmt.Sprint(item))
		}
		return out
	case string:
		var arr []any
		if json.Unmarshal([]byte(t), &arr) == nil {
			return actionList(arr)
		}
		if t != "" {
			return []string{t}
		}
	}
	return nil
}
