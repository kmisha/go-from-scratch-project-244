package code

import (
	"code/internal/model"
	"encoding/json"
	"maps"
	"slices"
)

func compare(a, b map[string]any) []model.Change {
	keys := maps.Clone(a)
	maps.Copy(keys, b)
	result := make([]model.Change, 0, len(keys))
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		old, had := a[key]
		curr, has := b[key]
		left, lok := old.(map[string]any)
		right, rok := curr.(map[string]any)
		item := model.Change{Key: key, Old: old, New: curr}
		switch {
		case !had:
			item.Type = "added"
		case !has:
			item.Type = "removed"
		case lok && rok:
			item = model.Change{Key: key, Type: "nested", Children: compare(left, right)}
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
