package logger

import (
	"log"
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

// Logger provides leveled logging
type Logger struct {
	debug   *log.Logger
	info    *log.Logger
	warning *log.Logger
	error   *log.Logger
	level   LogLevel
}

func NewLogger() *Logger {
	// Initialize loggers
	debugLogger := log.New(os.Stdout, "DEBUG: ", log.Ldate|log.Ltime)
	infoLogger := log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime)
	warningLogger := log.New(os.Stdout, "WARNING: ", log.Ldate|log.Ltime)
	errorLogger := log.New(os.Stdout, "ERROR: ", log.Ldate|log.Ltime)

	// Check LOG_LEVEL environment variable first
	logLevelStr := os.Getenv("LOG_LEVEL")
	var level LogLevel
	if logLevelStr != "" {
		level = ParseLogLevel(logLevelStr)
		infoLogger.Printf("Log level set to %s via LOG_LEVEL", level.String())
	} else {
		// Fallback to ENV variable
		env := os.Getenv("ENV")
		if strings.ToLower(env) == "development" {
			level = Debug // Show all logs in development
			infoLogger.Println("Environment set to development, log level set to DEBUG")
		} else {
			level = Info // Show Info and above in production or unknown environments
			if env == "" {
				warningLogger.Println("ENV not set, defaulting log level to INFO")
			} else if strings.ToLower(env) != "production" {
				warningLogger.Printf("Unrecognized ENV value '%s', defaulting log level to INFO", env)
			} else {
				infoLogger.Println("Environment set to production, log level set to INFO")
			}
		}
	}

	return &Logger{
		debug:   debugLogger,
		info:    infoLogger,
		warning: warningLogger,
		error:   errorLogger,
		level:   level,
	}
}

// shouldLog determines if a message at the given level should be logged
func (l *Logger) shouldLog(level LogLevel) bool {
	return level >= l.level
}

// Debug logs a debug message
func (l *Logger) Debug(msg string) {
	if l.shouldLog(Debug) {
		l.debug.Println(msg)
	}
}

// Info logs an info message
func (l *Logger) Info(msg string) {
	if l.shouldLog(Info) {
		l.info.Println(msg)
	}
}

// Warning logs a warning message
func (l *Logger) Warning(msg string) {
	if l.shouldLog(Warning) {
		l.warning.Println(msg)
	}
}

// Error logs an error message
func (l *Logger) Error(msg string) {
	if l.shouldLog(Error) {
		l.error.Println(msg)
	}
}

// Debugf logs a debug message with formatting
func (l *Logger) Debugf(format string, v ...interface{}) {
	if l.shouldLog(Debug) {
		l.debug.Printf(format, v...)
	}
}

// Infof logs an info message with formatting
func (l *Logger) Infof(format string, v ...interface{}) {
	if l.shouldLog(Info) {
		l.info.Printf(format, v...)
	}
}

// Warningf logs a warning message with formatting
func (l *Logger) Warningf(format string, v ...interface{}) {
	if l.shouldLog(Warning) {
		l.warning.Printf(format, v...)
	}
}

// Errorf logs an error message with formatting
func (l *Logger) Errorf(format string, v ...interface{}) {
	if l.shouldLog(Error) {
		l.error.Printf(format, v...)
	}
}
