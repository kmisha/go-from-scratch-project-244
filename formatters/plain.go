package formatters

import (
	"code/internal/model"
)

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

func plain(items []model.Change, prefix string) []string {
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
