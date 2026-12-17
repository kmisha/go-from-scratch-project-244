package code

import (
	"code/formatters"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"code/internal/parser"
)

func readFile(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	obj, err := parsers.Parse(data, strings.ToLower(filepath.Ext(path)))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return obj, nil
}

// GenDiff compares two configuration files and formats their differences.
func GenDiff(filepath1, filepath2, format string) (string, error) {
	left, err := readFile(filepath1)
	if err != nil {
		return "", err
	}
	right, err := readFile(filepath2)
	if err != nil {
		return "", err
	}
	return formatters.Render(compare(left, right), format)
}
