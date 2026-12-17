package code

import (
	"encoding/json"
	"maps"
	"slices"
)

type change struct {
	Key      string   `json:"key"`
	Type     string   `json:"type"`
	Old      any      `json:"oldValue"`
	New      any      `json:"newValue"`
	Children []change `json:"children,omitempty"`
}

func compare(a, b map[string]any) []change {
	keys := maps.Clone(a)
	maps.Copy(keys, b)
	result := make([]change, 0, len(keys))
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		old, had := a[key]
		curr, has := b[key]
		left, lok := old.(map[string]any)
		right, rok := curr.(map[string]any)
		item := change{Key: key, Old: old, New: curr}
		switch {
		case !had:
			item.Type = "added"
		case !has:
			item.Type = "removed"
		case lok && rok:
			item = change{Key: key, Type: "nested", Children: compare(left, right)}
		case equal(old, curr):
			item.Type = "unchanged"
		default:
			item.Type = "changed"
		}
		result = append(result, item)
	}
	return result
}

func equal(a, b any) bool {
	x, err := json.Marshal(a)
	y, otherErr := json.Marshal(b)
	return err == nil && otherErr == nil && string(x) == string(y)
}
