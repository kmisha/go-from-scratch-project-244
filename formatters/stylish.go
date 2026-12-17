package formatters

import (
	"code/internal/model"
	"fmt"
	"maps"
	"slices"
	"strings"
)

func value(v any, depth int) string {
	if v == nil {
		return "null"
	}
	if obj, ok := v.(map[string]any); ok {
		items := make([]model.Change, 0, len(obj))
		for _, key := range slices.Sorted(maps.Keys(obj)) {
			items = append(items, model.Change{Key: key, Type: "unchanged", Old: obj[key]})
		}
		return stylish(items, depth)
	}
	return fmt.Sprint(v)
}

func stylish(items []model.Change, depth int) string {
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
