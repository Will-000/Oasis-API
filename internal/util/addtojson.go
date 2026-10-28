package util

import (
	"encoding/json"
	"fmt"
)

func AddToJson(raw json.RawMessage, fields map[string]any) (json.RawMessage, error) {
	obj := make(map[string]json.RawMessage)

	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &obj); err != nil {
			return nil, err
		}
		if obj == nil {
			return nil, fmt.Errorf("RawMessage must contain a JSON object")
		}
	}

	for key, value := range fields {
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		obj[key] = encoded
	}

	result, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}

	return json.RawMessage(result), nil
}
