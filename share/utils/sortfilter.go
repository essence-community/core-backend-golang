package utils

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// операторы, которым разрешено сравнивать пустое значение записи
var nullOperators = map[string]bool{
	"null":        true,
	"is null":     true,
	"notnull":     true,
	"not null":    true,
	"is not null": true,
}

// ApplyJSONSortFilter применяет json.filter.jl_sort и json.filter.jl_filter к строкам результата
func ApplyJSONSortFilter(rows []map[string]any, raw any) []map[string]any {
	filter := jsonFilter(raw)
	if filter == nil {
		return rows
	}
	if orders, ok := filter["jl_sort"].([]any); ok && len(orders) > 0 {
		sort.SliceStable(rows, func(i, j int) bool {
			return compareSortRows(rows[i], rows[j], orders) < 0
		})
	}
	rules, ok := filter["jl_filter"].([]any)
	if !ok || len(rules) == 0 {
		return rows
	}
	kept := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		if matchJSONFilter(row, rules) {
			kept = append(kept, row)
		}
	}
	return kept
}

// jsonFilter достаёт объект filter из JSON параметра запроса
func jsonFilter(raw any) map[string]any {
	obj := jsonObject(raw)
	if obj == nil {
		return nil
	}
	filter, _ := obj["filter"].(map[string]any)
	return filter
}

// jsonObject приводит параметр json к map
func jsonObject(raw any) map[string]any {
	switch v := raw.(type) {
	case map[string]any:
		return v
	case string:
		if strings.TrimSpace(v) == "" {
			return nil
		}
		var obj map[string]any
		if json.Unmarshal([]byte(v), &obj) != nil {
			return nil
		}
		return obj
	default:
		return nil
	}
}

// compareSortRows сравнивает две строки по списку jl_sort
func compareSortRows(a, b map[string]any, orders []any) int {
	for _, item := range orders {
		ord, _ := item.(map[string]any)
		if ord == nil {
			continue
		}
		prop := fmt.Sprint(ord["property"])
		dir := strings.ToUpper(fmt.Sprint(ord["direction"]))
		if prop == "" || prop == "<nil>" || dir == "" || dir == "<nil>" {
			continue
		}
		av, aok := a[prop]
		bv, bok := b[prop]
		if (!aok || av == nil) && (!bok || bv == nil) {
			continue
		}
		if !aok || av == nil || !bok || bv == nil {
			continue
		}
		cmp := compareSortValue(av, bv, fmt.Sprint(ord["datatype"]), prop, fmt.Sprint(ord["format"]))
		if dir != "ASC" {
			cmp = -cmp
		}
		if cmp != 0 {
			return cmp
		}
	}
	return 0
}

// compareSortValue сравнивает два значения с учётом даты, числа и строки
func compareSortValue(a, b any, datatype, prop, format string) int {
	if isDateField(datatype, prop) {
		if at, aok := parseDate(a); aok {
			if bt, bok := parseDate(b); bok {
				at = truncDate(at, format)
				bt = truncDate(bt, format)
				switch {
				case at.Before(bt):
					return -1
				case at.After(bt):
					return 1
				default:
					return 0
				}
			}
		}
	}
	if af, aok := toFloat(a); aok {
		if bf, bok := toFloat(b); bok {
			switch {
			case af < bf:
				return -1
			case af > bf:
				return 1
			default:
				return 0
			}
		}
	}
	return strings.Compare(fmt.Sprint(a), fmt.Sprint(b))
}

// matchJSONFilter проверяет строку по всем правилам jl_filter
func matchJSONFilter(row map[string]any, rules []any) bool {
	for _, item := range rules {
		rule, _ := item.(map[string]any)
		if rule == nil {
			continue
		}
		prop := fmt.Sprint(rule["property"])
		op := strings.ToLower(fmt.Sprint(rule["operator"]))
		if prop == "" || prop == "<nil>" || op == "" || op == "<nil>" {
			continue
		}
		if !matchJSONRule(row[prop], op, rule["value"], fmt.Sprint(rule["datatype"]), prop, fmt.Sprint(rule["format"])) {
			return false
		}
	}
	return true
}

// matchJSONRule проверяет одно правило jl_filter
func matchJSONRule(record any, op string, value any, datatype, prop, format string) bool {
	if record == nil && !nullOperators[op] {
		return false
	}
	if value == nil && !nullOperators[op] {
		return true
	}
	switch op {
	case "gt", ">":
		return compareFilterValue(record, value, datatype, prop, format) > 0
	case "ge", ">=":
		return compareFilterValue(record, value, datatype, prop, format) >= 0
	case "lt", "<":
		return compareFilterValue(record, value, datatype, prop, format) < 0
	case "le", "<=":
		return compareFilterValue(record, value, datatype, prop, format) <= 0
	case "eq", "=":
		if isDateField(datatype, prop) {
			return compareFilterValue(record, value, datatype, prop, format) == 0
		}
		return fmt.Sprint(record) == fmt.Sprint(value)
	case "ne", "!=", "<>":
		if isDateField(datatype, prop) {
			return compareFilterValue(record, value, datatype, prop, format) != 0
		}
		return fmt.Sprint(record) != fmt.Sprint(value)
	case "like", "~":
		re, err := regexp.Compile("(?i)" + fmt.Sprint(value))
		return err == nil && re.MatchString(fmt.Sprint(record))
	case "not like", "notlike", "nl", "!~":
		re, err := regexp.Compile("(?i)" + fmt.Sprint(value))
		return err == nil && !re.MatchString(fmt.Sprint(record))
	case "null", "is null":
		return record == nil || fmt.Sprint(record) == ""
	case "notnull", "not null", "is not null":
		return record != nil && fmt.Sprint(record) != ""
	case "in":
		return inList(value, record)
	case "not in":
		return !inList(value, record)
	default:
		return true
	}
}

// compareFilterValue сравнивает значение записи с операндом фильтра
func compareFilterValue(record, value any, datatype, prop, format string) int {
	return compareSortValue(record, value, datatype, prop, format)
}

// inList проверяет вхождение значения в массив или подстроку
func inList(list, record any) bool {
	switch v := list.(type) {
	case []any:
		for _, item := range v {
			if fmt.Sprint(item) == fmt.Sprint(record) {
				return true
			}
		}
		return false
	case []string:
		for _, item := range v {
			if item == fmt.Sprint(record) {
				return true
			}
		}
		return false
	default:
		return strings.Contains(fmt.Sprint(list), fmt.Sprint(record))
	}
}

// isDateField определяет, что поле сравнивается как дата
func isDateField(datatype, prop string) bool {
	if datatype == "date" {
		return true
	}
	return strings.HasPrefix(prop, "cd_") || strings.HasPrefix(prop, "ct_") ||
		strings.HasPrefix(prop, "fd_") || strings.HasPrefix(prop, "ft_")
}

// parseDate разбирает дату из строки или time.Time
func parseDate(v any) (time.Time, bool) {
	switch t := v.(type) {
	case time.Time:
		return t, true
	case string:
		for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
			if parsed, err := time.Parse(layout, t); err == nil {
				return parsed, true
			}
		}
	}
	return time.Time{}, false
}

// truncDate обрезает дату до точности format: 1 год, 2 месяц, 3 день, 4 час, 5 минута, 6 секунда
func truncDate(t time.Time, format string) time.Time {
	switch format {
	case "1":
		return time.Date(t.Year(), 1, 1, 0, 0, 0, 0, t.Location())
	case "2":
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
	case "4":
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, t.Location())
	case "5":
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, t.Location())
	case "6":
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, t.Location())
	default:
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	}
}

// toFloat приводит число или числовую строку к float64
func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case float32:
		return float64(n), true
	case float64:
		return n, true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(n, 64)
		return f, err == nil
	default:
		return 0, false
	}
}
