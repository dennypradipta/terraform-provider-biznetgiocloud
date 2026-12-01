package api

import (
	"encoding/json"
	"strings"
)

// sensitiveKeys adalah potongan nama field yang tidak boleh masuk state.
var sensitiveKeys = []string{"password", "passwd", "secret", "token", "private", "sshkeys", "apikey"}

// Redact menyalin JSON dan mengganti field sensitif dengan "***", supaya body
// mentah bisa disimpan sebagai atribut `raw` tanpa membocorkan kredensial.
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
