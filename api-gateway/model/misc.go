package model

import (
	"net/http"
)

// Logger defines the logging interface
type Logger interface {
	Printf(format string, v ...interface{})
	Println(v ...interface{})
}

// HTTPClient defines the HTTP client interface
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// Config holds configuration values
type Config struct {
	SpaymDetectionURL  string   // URL of the Spaym Detection microservice
	JWTSecret          string   // Secret key for JWT validation
	Env                string   // Environment (development or production)
	CORSAllowedOrigins []string // Allowed CORS origins
}

// PredictionRequest represents the JSON request body for /api/predict_spam
type PredictionRequest struct {
	Text string `json:"text"`
}

// PredictionResponse represents the JSON response from Spaym Detection
type PredictionResponse struct {
	Text       string `json:"text"`
	Prediction string `json:"prediction"`
	Error      string `json:"error,omitempty"`
}
