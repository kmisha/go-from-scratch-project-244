package formatters

import (
	"code/internal/model"
	"encoding/json"
)

func asJSON(diff []model.Change) (string, error) {
	b, err := json.MarshalIndent(map[string][]model.Change{"diff": diff}, "", "  ")
	return string(b), err
}
