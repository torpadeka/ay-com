package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetEnv(t *testing.T) {
	t.Run("Environment variable set", func(t *testing.T) {
		t.Setenv("TEST_KEY", "test_value")
		result := GetEnv("TEST_KEY", "default")
		assert.Equal(t, "test_value", result)
	})

	t.Run("Environment variable not set", func(t *testing.T) {
		result := GetEnv("NON_EXISTENT_KEY", "default")
		assert.Equal(t, "default", result)
	})
}

func TestGetSpaymDetectionURL(t *testing.T) {
	t.Run("Custom URL", func(t *testing.T) {
		t.Setenv("SPAYM_DETECTION_URL", "http://custom:5000")
		result := GetSpaymDetectionURL()
		assert.Equal(t, "http://custom:5000", result)
	})

	t.Run("Docker environment", func(t *testing.T) {
		t.Setenv("DOCKER_CONTAINER", "true")
		result := GetSpaymDetectionURL()
		assert.Equal(t, "http://spaym-detection:5000", result)
	})

	t.Run("Local environment", func(t *testing.T) {
		result := GetSpaymDetectionURL()
		assert.Equal(t, "http://localhost:5000", result)
	})
}

func TestGetCORSAllowedOrigins(t *testing.T) {
	t.Run("Custom origins", func(t *testing.T) {
		t.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com,http://localhost:5173")
		result := GetCORSAllowedOrigins()
		assert.Equal(t, []string{"http://example.com", "http://localhost:5173"}, result)
	})

	t.Run("Default origins", func(t *testing.T) {
		result := GetCORSAllowedOrigins()
		assert.Equal(t, []string{"http://localhost:5173"}, result)
	})
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		{"short string", "hello", 10, "hello"},
		{"truncate with ellipsis", "hello world", 8, "hello..."},
		{"empty string", "", 5, ""},
		{"exact length", "abc", 3, "abc"},
		{"maxLen less than ellipsis", "hello", 2, "he"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Truncate(tt.input, tt.maxLen)
			assert.Equal(t, tt.expected, result)
			if len(tt.expected) > tt.maxLen {
				t.Errorf("Result length %d exceeds maxLen %d", len(tt.expected), tt.maxLen)
			}
		})
	}
}
