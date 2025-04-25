package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
	"github.com/torpadeka/ay-com/api-gateway/model"
)

type mockHTTPClient struct {
	DoFunc func(req *http.Request) (*http.Response, error)
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	if m.DoFunc != nil {
		return m.DoFunc(req)
	}
	return nil, errors.New("no mock response")
}

type mockLogger struct{}

func (m *mockLogger) Println(v ...interface{})               {}
func (m *mockLogger) Printf(format string, v ...interface{}) {}

func TestAuthenticate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger := &mockLogger{}
	config := model.Config{JWTSecret: "test-secret"}

	t.Run("Valid JWT", func(t *testing.T) {
		r := gin.Default()
		r.POST("/test", Authenticate(config, logger), func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "authenticated"})
		})

		now := time.Now()
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": "user123",
			"iat": now.Unix(),
			"exp": now.Add(time.Hour).Unix(),
		})
		tokenString, err := token.SignedString([]byte("test-secret"))
		assert.NoError(t, err)

		req, _ := http.NewRequest(http.MethodPost, "/test", nil)
		req.Header.Set("Authorization", "Bearer "+tokenString)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var result map[string]string
		err = json.Unmarshal(w.Body.Bytes(), &result)
		assert.NoError(t, err)
		assert.Equal(t, "authenticated", result["status"])
	})

	t.Run("Missing Authorization Header", func(t *testing.T) {
		r := gin.Default()
		r.POST("/test", Authenticate(config, logger), func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "authenticated"})
		})

		req, _ := http.NewRequest(http.MethodPost, "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		var result map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &result)
		assert.NoError(t, err)
		assert.Equal(t, "Missing Authorization header", result["error"])
	})

	t.Run("Invalid Authorization Format", func(t *testing.T) {
		r := gin.Default()
		r.POST("/test", Authenticate(config, logger), func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "authenticated"})
		})

		req, _ := http.NewRequest(http.MethodPost, "/test", nil)
		req.Header.Set("Authorization", "Invalid")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		var result map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &result)
		assert.NoError(t, err)
		assert.Equal(t, "Invalid Authorization header", result["error"])
	})

	t.Run("Invalid JWT", func(t *testing.T) {
		r := gin.Default()
		r.POST("/test", Authenticate(config, logger), func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "authenticated"})
		})

		req, _ := http.NewRequest(http.MethodPost, "/test", nil)
		req.Header.Set("Authorization", "Bearer invalid-token")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		var result map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &result)
		assert.NoError(t, err)
		assert.Equal(t, "Invalid JWT", result["error"])
	})
}

func TestPredictSpamHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger := &mockLogger{}
	config := model.Config{SpaymDetectionURL: "http://mock"}

	setupRouter := func(client model.HTTPClient) *gin.Engine {
		r := gin.Default()
		r.POST("/api/predict_spam", PredictSpamHandler(config, logger, client))
		return r
	}

	t.Run("Valid Request", func(t *testing.T) {
		mockClient := &mockHTTPClient{
			DoFunc: func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"text": "test", "prediction": "spam"}`)),
				}, nil
			},
		}
		r := setupRouter(mockClient)

		body, _ := json.Marshal(model.PredictionRequest{Text: "test text"})
		req, _ := http.NewRequest(http.MethodPost, "/api/predict_spam", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var result model.PredictionResponse
		err := json.Unmarshal(w.Body.Bytes(), &result)
		assert.NoError(t, err)
		assert.Equal(t, "test", result.Text)
		assert.Equal(t, "spam", result.Prediction)
	})

	t.Run("Invalid JSON", func(t *testing.T) {
		mockClient := &mockHTTPClient{}
		r := setupRouter(mockClient)

		req, _ := http.NewRequest(http.MethodPost, "/api/predict_spam", strings.NewReader("invalid"))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var result map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &result)
		assert.NoError(t, err)
		assert.Equal(t, "Invalid request body", result["error"])
	})

	t.Run("Text Too Short", func(t *testing.T) {
		mockClient := &mockHTTPClient{}
		r := setupRouter(mockClient)

		body, _ := json.Marshal(model.PredictionRequest{Text: "hi"})
		req, _ := http.NewRequest(http.MethodPost, "/api/predict_spam", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var result map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &result)
		assert.NoError(t, err)
		assert.Equal(t, "Text must contain at least 2 words", result["error"])
	})

	t.Run("Service Unavailable", func(t *testing.T) {
		mockClient := &mockHTTPClient{
			DoFunc: func(req *http.Request) (*http.Response, error) {
				return nil, errors.New("service unavailable")
			},
		}
		r := setupRouter(mockClient)

		body, _ := json.Marshal(model.PredictionRequest{Text: "test text"})
		req, _ := http.NewRequest(http.MethodPost, "/api/predict_spam", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var result map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &result)
		assert.NoError(t, err)
		assert.Equal(t, "Failed to contact prediction service", result["error"])
	})

	t.Run("Non-OK Status from Spaym Detection", func(t *testing.T) {
		mockClient := &mockHTTPClient{
			DoFunc: func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusBadRequest,
					Body:       io.NopCloser(strings.NewReader(`{"error": "Invalid input"}`)),
				}, nil
			},
		}
		r := setupRouter(mockClient)

		body, _ := json.Marshal(model.PredictionRequest{Text: "test text"})
		req, _ := http.NewRequest(http.MethodPost, "/api/predict_spam", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var result map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &result)
		assert.NoError(t, err)
		assert.Equal(t, "Invalid input", result["error"])
	})
}

func TestServeSwagger(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger := &mockLogger{}
	r := gin.Default()
	r.GET("/swagger.yaml", ServeSwagger(logger))

	req, _ := http.NewRequest(http.MethodGet, "/swagger.yaml", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code, "Expected 200 OK, got %d %s", w.Code, http.StatusText(w.Code))
	if w.Code != http.StatusOK {
		t.Logf("Response body: %s", w.Body.String())
	}
}

func TestHealthHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger := &mockLogger{}
	r := gin.Default()
	r.GET("/health", HealthHandler(logger))

	req, _ := http.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var result map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, "healthy", result["status"])
}
