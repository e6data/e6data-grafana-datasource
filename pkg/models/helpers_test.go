package models

import (
	"encoding/json"
	"strings"
)

func marshalForTest(v any) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}

func contains(haystack, needle string) bool {
	return strings.Contains(haystack, needle)
}
