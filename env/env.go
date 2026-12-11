// Package env reads typed values from environment variables with fallbacks.
package env

import (
	"os"
	"strconv"
)

// String returns the value of the environment variable key, or fallback when
// it is unset or empty.
func String(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// Bool returns the environment variable key parsed with strconv.ParseBool
// ("1", "t", "true", "0", "f", "false", …), or fallback when it is unset,
// empty or not a valid boolean.
func Bool(key string, fallback bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
