package config

import (
	"encoding/json"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"strings"
)

func LoadFile(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data, FormatFromPath(path))
}

func Parse(data []byte, format string) (any, error) {
	var value any
	var err error

	switch strings.ToLower(format) {
	case "json":
		err = json.Unmarshal(data, &value)
	default:
		err = yaml.Unmarshal(data, &value)
	}

	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", format, err)
	}
	return normalize(value), nil
}

func ParseAuto(data []byte) (any, error) {
	return Parse(data, DetectFormat(data))
}

func normalize(value any) any {
	switch x := value.(type) {
	case map[string]any:
		out := make(map[string]any)
		for k, v := range x {
			out[k] = normalize(v)
		}
		return out

	case map[any]any:
		out := make(map[string]any)
		for k, v := range x {
			out[fmt.Sprint(k)] = normalize(v)
		}
		return out

	case []any:
		out := make([]any, len(x))
		for i, v := range x {
			out[i] = normalize(v)
		}
		return out
	default:
		return value
	}
}

func FormatFromPath(path string) string {
	if strings.EqualFold(filepath.Ext(path), ".json") {
		return "json"
	}
	return "yaml"
}

func DetectFormat(data []byte) string {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		return "json"
	}
	return "yaml"
}
