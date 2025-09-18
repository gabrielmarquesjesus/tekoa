package shared

import (
	"os"
)

func LoadEnv() {
	// Loads environment variables from the OS
	// Extend to read .env if needed
}

func GetEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func GetServerAddr() string {
	return GetEnv("SERVER_ADDR", ":8080")
}
