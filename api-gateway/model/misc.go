package model

import (
	"net/http"
)

type Logger interface {
	Printf(format string, v ...interface{})
	Println(v ...interface{})
}

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type Config struct {
	SpaymDetectionURL  string
	JWTSecret          string
	Env                string
	CORSAllowedOrigins []string
}

type PredictionRequest struct {
	Text string `json:"text"`
}

type PredictionResponse struct {
	Text       string `json:"text"`
	Prediction string `json:"prediction"`
	Error      string `json:"error,omitempty"`
}
