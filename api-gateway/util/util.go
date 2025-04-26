package util

import (
	"os"
	"strings"
)

// GetEnv retrieves an environment variable or returns a fallback
func GetEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// GetSpaymDetectionURL determines the Spaym Detection URL
func GetSpaymDetectionURL() string {
	if url, exists := os.LookupEnv("SPAYM_DETECTION_URL"); exists {
		return url
	}
	if IsDocker() {
		return "http://spaym-detection:5000"
	}
	return "http://localhost:5000"
}

// IsDocker checks if running in a Docker container
func IsDocker() bool {
	if _, err := os.Stat("\\.dockerenv"); err == nil {
		return true
	}
	return os.Getenv("DOCKER_CONTAINER") != ""
}

// GetCORSAllowedOrigins retrieves CORS allowed origins from environment
func GetCORSAllowedOrigins() []string {
	if origins, exists := os.LookupEnv("CORS_ALLOWED_ORIGINS"); exists && origins != "" {
		return strings.Split(origins, ",")
	}
	return []string{"http://localhost:5173"}
}

// Truncate shortens a string for logging, ensuring total length is at most n
func Truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if len(s) <= n {
		return s
	}
	if n < 3 {
		return s[:n]
	}
	return s[:n-3] + "..."
}
