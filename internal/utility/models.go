package utils

import (
	"encoding/json"
	"fmt"
)

func UnmarshalJSONField(src interface{}, dest interface{}) error {
	if src == nil {
		// Optionally, you can set dest to its zero value if NULL
		return nil
	}

	var data []byte

	switch v := src.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("unsupported source type %T, expected []byte or string", src)
	}

	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return nil
}

func ParseJSONRaw(raw json.RawMessage) map[string]interface{} {
	if len(raw) == 0 {
		return nil
	}

	var data map[string]interface{}
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil
	}
	return data
}
