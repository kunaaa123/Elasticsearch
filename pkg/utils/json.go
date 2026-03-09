package utils

import (
	"encoding/json"
)

func MapToJSONString(m map[string]string) (string, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
