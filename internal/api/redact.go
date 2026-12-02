package api

import (
	"encoding/json"
	"strings"
)

// sensitiveKeys are fragments of field names that must not enter state.
var sensitiveKeys = []string{"password", "passwd", "secret", "token", "private", "sshkeys", "apikey"}

// Redact copies JSON and replaces sensitive fields with "***", so the raw
// body can be stored in the `raw` attribute without leaking credentials.
func Redact(raw []byte) string {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return string(raw)
	}
	mask(v)
	out, err := json.Marshal(v)
	if err != nil {
		return string(raw)
	}
	return string(out)
}

func mask(v any) {
	switch node := v.(type) {
	case map[string]any:
		for key, val := range node {
			lower := strings.ToLower(key)
			hidden := false
			for _, want := range sensitiveKeys {
				if strings.Contains(lower, want) {
					node[key] = "***"
					hidden = true
					break
				}
			}
			if !hidden {
				mask(val)
			}
		}
	case []any:
		for _, val := range node {
			mask(val)
		}
	}
}
