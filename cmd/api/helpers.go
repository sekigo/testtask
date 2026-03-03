package main

import (
	"os"
	"strconv"
)

func getEnvInt(key string, fallback int) int {
	envalue := os.Getenv(key)
	if envalue == "" {
		return fallback

	}
	value, err := strconv.Atoi(envalue)
	if err != nil {
		return fallback
	}
	return value
}

func getEnv(key string, fallback string) string {
	envalue := os.Getenv(key)
	if envalue == "" {
		return fallback
	}
	return envalue
}
