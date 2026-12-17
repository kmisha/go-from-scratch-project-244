package code

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

func render(diff []change, format string) (string, error) {
	switch format {
	case "stylish", "":
		return stylish(diff, 0), nil
	case "plain":
		return strings.Join(plain(diff, ""), "\n"), nil
	case "json":
		b, err := json.MarshalIndent(diff, "", "  ")
		return string(b), err
	default:
		return "", fmt.Errorf("unknown format: %s", format)
	}
}

func value(v any, depth int) string {
	if v == nil {
		return "null"
	}
	if obj, ok := v.(map[string]any); ok {
		items := make([]change, 0, len(obj))
		for _, key := range slices.Sorted(maps.Keys(obj)) {
			items = append(items, change{Key: key, Type: "unchanged", Old: obj[key]})
		}
		return stylish(items, depth)
	}
	return fmt.Sprint(v)
}

func stylish(items []change, depth int) string {
	pad := strings.Repeat("    ", depth)
	lines := []string{"{"}
	for _, item := range items {
		line := func(mark, content string) { lines = append(lines, pad+"  "+mark+" "+item.Key+": "+content) }
		switch item.Type {
		case "nested":
			line(" ", stylish(item.Children, depth+1))
		case "unchanged":
			line(" ", value(item.Old, depth+1))
		case "removed":
			line("-", value(item.Old, depth+1))
		case "added":
			line("+", value(item.New, depth+1))
		case "changed":
			line("-", value(item.Old, depth+1))
			line("+", value(item.New, depth+1))
		}
	}
	return strings.Join(append(lines, pad+"}"), "\n")
}

func describe(v any) string {
	switch x := v.(type) {
	case string:
		return "'" + x + "'"
	case map[string]any, []any:
		return "[complex value]"
	default:
		return value(v, 0)
	}
}

func plain(items []change, prefix string) []string {
	var lines []string
	for _, item := range items {
		path := prefix + item.Key
		label := "Property '" + path + "' was "
		switch item.Type {
		case "nested":
			lines = append(lines, plain(item.Children, path+".")...)
		case "added":
			lines = append(lines, label+"added with value: "+describe(item.New))
		case "removed":
			lines = append(lines, label+"removed")
		case "changed":
			lines = append(lines, label+"updated. From "+describe(item.Old)+" to "+describe(item.New))
		}
	}
	return lines
}
