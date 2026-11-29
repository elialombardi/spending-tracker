package config

import (
	"fmt"
	"os"
	"strconv"
)

func String(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func Bool(key string, fallback bool) (bool, error) {
	value, present := os.LookupEnv(key)
	if !present {
		return fallback, nil
	}
	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean: %w", key, err)
	}
	return enabled, nil
}
