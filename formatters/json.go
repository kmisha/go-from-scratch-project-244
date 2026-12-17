package formatters

import (
	"code/internal/model"
	"encoding/json"
)

func asJSON(diff []model.Change) (string, error) {
	b, err := json.MarshalIndent(diff, "", "  ")
	return string(b), err
}
