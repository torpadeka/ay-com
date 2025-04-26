package route

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/torpadeka/ay-com/api-gateway/model"
)

type mockLogger struct {
	logs []string
}

func (m *mockLogger) Printf(format string, v ...interface{}) {
	m.logs = append(m.logs, format)
}

func (m *mockLogger) Println(v ...interface{}) {
	m.logs = append(m.logs, "println")
}

func TestCORSMiddleware(t *testing.T) {
	allowedOrigins := []string{"http://localhost:5173", "http://example.com"}

	// Test allowed origin
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORSMiddleware(allowedOrigins))
	r.GET("/test", func(c *gin.Context) { c.String(http.StatusOK, "OK") })
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "http://localhost:5173", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "GET, POST, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
	assert.Equal(t, "Content-Type, Authorization", w.Header().Get("Access-Control-Allow-Headers"))

	// Test disallowed origin
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "http://not-allowed.com")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))

	// Test OPTIONS request
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("OPTIONS", "/test", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "http://localhost:5173", w.Header().Get("Access-Control-Allow-Origin"))
}

func TestSetupRouter(t *testing.T) {
	logger := &mockLogger{}
	config := model.Config{
		SpaymDetectionURL:  "http://mock-spaym:5000",
		JWTSecret:          "test-secret",
		CORSAllowedOrigins: []string{"http://localhost:5173"},
	}

	router := SetupRouter(config, logger)

	// Test /health endpoint
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"status":"healthy"}`, w.Body.String())

	// Test /swagger.yaml endpoint (file not found)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/swagger.yaml", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "Swagger file not found", w.Body.String())

	// Test /api/predict_spam without Authorization
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/predict_spam", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.JSONEq(t, `{"error":"Missing Authorization header"}`, w.Body.String())
}
