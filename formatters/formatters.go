package formatters

import (
	"code/internal/model"
	"fmt"
	"strings"
)

func Render(diff []model.Change, format string) (string, error) {
	switch format {
	case "stylish", "":
		return stylish(diff, 0), nil
	case "plain":
		return strings.Join(plain(diff, ""), "\n"), nil
	case "json":
		return asJSON(diff)
	default:
		return "", fmt.Errorf("unknown format: %s", format)
	}
}
