package util

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetEnv(t *testing.T) {
	// Set an environment variable
	os.Setenv("TEST_KEY", "test_value")
	defer os.Unsetenv("TEST_KEY")

	// Test with existing env var
	assert.Equal(t, "test_value", GetEnv("TEST_KEY", "fallback"))

	// Test with non-existing env var
	assert.Equal(t, "fallback", GetEnv("NON_EXISTING_KEY", "fallback"))
}

func TestGetSpaymDetectionURL(t *testing.T) {
	// Test with environment variable
	os.Setenv("SPAYM_DETECTION_URL", "http://custom-spaym:5000")
	defer os.Unsetenv("SPAYM_DETECTION_URL")
	assert.Equal(t, "http://custom-spaym:5000", GetSpaymDetectionURL())

	// Test without environment variable
	os.Unsetenv("SPAYM_DETECTION_URL")
	assert.Equal(t, "http://localhost:5000", GetSpaymDetectionURL())
}

func TestGetCORSAllowedOrigins(t *testing.T) {
	// Test with environment variable
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com,http://test.com")
	defer os.Unsetenv("CORS_ALLOWED_ORIGINS")
	origins := GetCORSAllowedOrigins()
	assert.Equal(t, []string{"http://example.com", "http://test.com"}, origins)

	// Test with empty environment variable
	os.Setenv("CORS_ALLOWED_ORIGINS", "")
	origins = GetCORSAllowedOrigins()
	assert.Equal(t, []string{"http://localhost:5173"}, origins)

	// Test without environment variable
	os.Unsetenv("CORS_ALLOWED_ORIGINS")
	origins = GetCORSAllowedOrigins()
	assert.Equal(t, []string{"http://localhost:5173"}, origins)
}

func TestTruncate(t *testing.T) {
	// Test with string shorter than limit
	assert.Equal(t, "short", Truncate("short", 10))

	// Test with string equal to limit
	assert.Equal(t, "exactlyten", Truncate("exactlyten", 10))

	// Test with string longer than limit
	assert.Equal(t, "longstring...", Truncate("longstringhere", 13))

	// Test with limit less than 3
	assert.Equal(t, "lo", Truncate("longstring", 2))

	// Test with limit 0
	assert.Equal(t, "", Truncate("longstring", 0))

	// Test with negative limit
	assert.Equal(t, "", Truncate("longstring", -1))
}
