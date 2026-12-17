package parsers

import (
	"encoding/json"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// Parse decodes an object using the specified file extension.
func Parse(data []byte, ext string) (map[string]any, error) {
	var obj map[string]any
	var err error
	switch ext {
	case ".json":
		err = json.Unmarshal(data, &obj)
	case ".yaml", ".yml":
		err = yaml.Unmarshal(data, &obj)
	default:
		return nil, fmt.Errorf("unsupported file type: %s", ext)
	}
	if err != nil {
		return nil, err
	}
	if obj == nil {
		return nil, fmt.Errorf("expected a configuration object")
	}
	return obj, nil
}
