package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

type mockHTTPClient struct {
	resp *http.Response
	err  error
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return m.resp, m.err
}

func setupRouter(handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/test", handler)  // For HealthHandler, ServeSwagger
	r.POST("/test", handler) // For PredictSpam
	return r
}

func TestHealthHandler(t *testing.T) {
	logger := &mockLogger{}
	r := setupRouter(HealthHandler(logger))
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"status":"healthy"}`, w.Body.String())
	assert.Contains(t, logger.logs, "println") // Health check requested
}

func TestAuthenticate(t *testing.T) {
	cwd, err := os.Getwd()
	require.NoError(t, err)
	t.Logf("Current working directory: %s", cwd)

	// Construct the path to the .env file in the parent directory (api-gateway/)
	envPath := filepath.Join(cwd, "..", ".env")
	t.Logf("Looking for .env file at: %s", envPath)

	// Check if the .env file exists
	_, err = os.Stat(envPath)
	if err != nil {
		if os.IsNotExist(err) {
			require.FailNow(t, "The .env file does not exist", "Expected .env file at %s, but it was not found. Please create it with JWT_SECRET set.", envPath)
		} else {
			require.FailNow(t, "Failed to check for .env file", "Error accessing %s: %v", envPath, err)
		}
	}

	// Load .env file
	err = godotenv.Load(envPath)
	if err != nil {
		require.FailNow(t, "Failed to load .env file", "Ensure the .env file at %s is readable and contains JWT_SECRET: %v", envPath, err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	require.NotEmpty(t, jwtSecret, "JWT_SECRET must be set in .env")

	logger := &mockLogger{}
	config := model.Config{JWTSecret: jwtSecret}

	// Test missing Authorization header
	r := setupRouter(Authenticate(config, logger))
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.JSONEq(t, `{"error":"Missing Authorization header"}`, w.Body.String())
	assert.Contains(t, logger.logs, "println") // Missing Authorization header

	// Test invalid Authorization header format
	logger.logs = nil
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Invalid")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.JSONEq(t, `{"error":"Invalid Authorization header"}`, w.Body.String())
	assert.Contains(t, logger.logs, "println") // Invalid Authorization header format

	// Test invalid JWT
	logger.logs = nil
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.JSONEq(t, `{"error":"Invalid JWT"}`, w.Body.String())
	assert.Contains(t, logger.logs, "Invalid JWT: %v")

	// Test valid JWT
	logger.logs = nil
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "user123",
	})
	tokenString, err := token.SignedString([]byte(jwtSecret))
	require.NoError(t, err)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code) // Should proceed to next handler
}

func TestPredictSpam(t *testing.T) {
	logger := &mockLogger{}
	config := model.Config{SpaymDetectionURL: "http://mock-spaym:5000"}

	// Default mock client for cases where HTTP request is not expected to be called
	defaultMockClient := &mockHTTPClient{
		resp: nil,
		err:  http.ErrNotSupported, // Ensure an error is returned if Do is called unexpectedly
	}

	// Test invalid JSON body
	r := setupRouter(PredictSpam(config, logger, defaultMockClient))
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/test", bytes.NewBuffer([]byte(`{"text":123}`)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.JSONEq(t, `{"error":"Invalid request body"}`, w.Body.String())
	assert.Contains(t, logger.logs, "Invalid request body: %v")

	// Test text too short
	logger.logs = nil
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/test", bytes.NewBuffer([]byte(`{"text":"one"}`)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.JSONEq(t, `{"error":"Text must contain at least 2 words"}`, w.Body.String())
	assert.Contains(t, logger.logs, "println") // Text must contain at least 2 words

	// Test successful prediction
	logger.logs = nil
	mockResp := model.PredictionResponse{Text: "two words", Prediction: "spam", Error: ""}
	respData, err := json.Marshal(mockResp)
	require.NoError(t, err)
	successClient := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(respData)),
		},
		err: nil,
	}
	r = setupRouter(PredictSpam(config, logger, successClient))
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/test", bytes.NewBuffer([]byte(`{"text":"two words"}`)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"text":"two words","prediction":"spam"}`, w.Body.String())
	assert.Contains(t, logger.logs, "Successfully processed predict_spam for text: %s")

	// Test prediction service error (non-200 status code)
	logger.logs = nil
	errResp := model.PredictionResponse{Text: "two words", Prediction: "", Error: "prediction failed"}
	errData, err := json.Marshal(errResp)
	require.NoError(t, err)
	errClient := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusInternalServerError,
			Body:       io.NopCloser(bytes.NewReader(errData)),
		},
		err: nil,
	}
	r = setupRouter(PredictSpam(config, logger, errClient))
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/test", bytes.NewBuffer([]byte(`{"text":"two words"}`)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.JSONEq(t, `{"error":"prediction failed"}`, w.Body.String())

	// Test HTTP client error (httpClient.Do returns an error)
	logger.logs = nil
	failureClient := &mockHTTPClient{
		resp: nil,
		err:  http.ErrNotSupported,
	}
	r = setupRouter(PredictSpam(config, logger, failureClient))
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/test", bytes.NewBuffer([]byte(`{"text":"two words"}`)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.JSONEq(t, `{"error":"Failed to contact prediction service"}`, w.Body.String())
	assert.Contains(t, logger.logs, "Failed to contact Spaym Detection: %v")

	// Test invalid response from prediction service
	logger.logs = nil
	invalidClient := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader([]byte(`{invalid`))), // Syntactically invalid JSON
		},
		err: nil,
	}
	r = setupRouter(PredictSpam(config, logger, invalidClient))
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/test", bytes.NewBuffer([]byte(`{"text":"two words"}`)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.JSONEq(t, `{"error":"Invalid response from prediction service"}`, w.Body.String())
	assert.Contains(t, logger.logs, "Failed to decode Spaym Detection response: %v")
}

func TestServeSwagger(t *testing.T) {
	logger := &mockLogger{}

	// Test file not found
	r := setupRouter(ServeSwagger(logger))
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "Swagger file not found", w.Body.String())
	assert.Contains(t, logger.logs, "Swagger file not found at %s: %v")

	// Test file exists
	logger.logs = nil
	swaggerPath := filepath.Join("..", "swagger.yaml")
	err := os.WriteFile(swaggerPath, []byte("test content"), 0644)
	require.NoError(t, err)
	defer os.Remove(swaggerPath)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "test content", w.Body.String())
}

func TestRespondWithError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	respondWithError(c, http.StatusBadRequest, "test error")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.JSONEq(t, `{"error":"test error"}`, w.Body.String())
}
