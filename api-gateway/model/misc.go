package model

import (
	"log"
	"net/http"
	"os"
	"strings"
)

// LogLevel represents the logging level
type LogLevel int

const (
	Debug LogLevel = iota
	Info
	Warning
	Error
)

// String converts a LogLevel to its string representation
func (l LogLevel) String() string {
	return []string{"DEBUG", "INFO", "WARNING", "ERROR"}[l]
}

// ParseLogLevel converts a string to a LogLevel
func ParseLogLevel(level string) LogLevel {
	switch strings.ToLower(level) {
	case "debug":
		return Debug
	case "info":
		return Info
	case "warning":
		return Warning
	case "error":
		return Error
	default:
		return Info // Default to Info if invalid
	}
}

// Logger interface with leveled logging methods
type Logger interface {
	Debugf(format string, v ...interface{})
	Infof(format string, v ...interface{})
	Warningf(format string, v ...interface{})
	Errorf(format string, v ...interface{})
	Debug(msg string)
	Info(msg string)
	Warning(msg string)
	Error(msg string)
}

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type Config struct {
	SpaymDetectionURL  string
	JWTSecret          string
	Env                string
	CORSAllowedOrigins []string
	SupabaseUrl        string
	SupabaseKey        string
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	FrontendURL        string
	CaptchaSecretKey   string
}

type PredictionRequest struct {
	Text string `json:"text"`
}

type PredictionResponse struct {
	Text       string `json:"text"`
	Prediction string `json:"prediction"`
	Error      string `json:"error,omitempty"`
}

// GatewayLogger implements the Logger interface
type GatewayLogger struct {
	level LogLevel
}

// NewLogger creates a new GatewayLogger with a level based on environment variables
func NewLogger() *GatewayLogger {
	// Check LOG_LEVEL environment variable
	logLevelStr := os.Getenv("LOG_LEVEL")
	var level LogLevel
	if logLevelStr != "" {
		level = ParseLogLevel(logLevelStr)
	} else {
		// Fallback to ENV variable
		env := os.Getenv("ENV")
		if strings.ToLower(env) == "development" {
			level = Debug // Show all logs in development
		} else {
			level = Info // Show info and above in production
		}
	}

	return &GatewayLogger{
		level: level,
	}
}

// shouldLog determines if a message at the given level should be logged
func (l *GatewayLogger) shouldLog(level LogLevel) bool {
	return level >= l.level
}

// Debugf logs a debug message with formatting
func (l *GatewayLogger) Debugf(format string, v ...interface{}) {
	if l.shouldLog(Debug) {
		log.Printf("DEBUG: "+format, v...)
	}
}

// Infof logs an info message with formatting
func (l *GatewayLogger) Infof(format string, v ...interface{}) {
	if l.shouldLog(Info) {
		log.Printf("INFO: "+format, v...)
	}
}

// Warningf logs a warning message with formatting
func (l *GatewayLogger) Warningf(format string, v ...interface{}) {
	if l.shouldLog(Warning) {
		log.Printf("WARNING: "+format, v...)
	}
}

// Errorf logs an error message with formatting
func (l *GatewayLogger) Errorf(format string, v ...interface{}) {
	if l.shouldLog(Error) {
		log.Printf("ERROR: "+format, v...)
	}
}

// Debug logs a debug message
func (l *GatewayLogger) Debug(msg string) {
	if l.shouldLog(Debug) {
		log.Println("DEBUG: " + msg)
	}
}

// Info logs an info message
func (l *GatewayLogger) Info(msg string) {
	if l.shouldLog(Info) {
		log.Println("INFO: " + msg)
	}
}

// Warning logs a warning message
func (l *GatewayLogger) Warning(msg string) {
	if l.shouldLog(Warning) {
		log.Println("WARNING: " + msg)
	}
}

// Error logs an error message
func (l *GatewayLogger) Error(msg string) {
	if l.shouldLog(Error) {
		log.Println("ERROR: " + msg)
	}
}
