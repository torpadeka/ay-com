package main

import (
	"log"
	"os"

	"github.com/torpadeka/ay-com/api-gateway/model"
	"github.com/torpadeka/ay-com/api-gateway/route"
)

func main() {
	// Initialize logger
	logger := log.New(os.Stdout, "[API-Gateway] ", log.Ldate|log.Ltime|log.Lshortfile)

	// Load configuration
	config := model.Config{
		SpaymDetectionURL:  model.GetSpaymDetectionURL(),
		JWTSecret:          model.GetEnv("JWT_SECRET", "your-secret-key-please-change-in-production"),
		Env:                model.GetEnv("ENV", "development"),
		CORSAllowedOrigins: model.GetCORSAllowedOrigins(),
	}

	// Adjust log format
	if config.Env == "development" {
		logger.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	} else {
		logger.SetFlags(log.Ldate | log.Ltime)
	}

	logger.Println("Starting API Gateway...")
	logger.Printf("Using Spaym Detection URL: %s", config.SpaymDetectionURL)
	logger.Printf("CORS Allowed Origins: %v", config.CORSAllowedOrigins)

	// Initialize router
	router := route.SetupRouter(config, logger)

	// Start server
	port := model.GetEnv("PORT", "8080")
	logger.Printf("Listening on port %s", port)
	if err := router.Run(":" + port); err != nil {
		logger.Fatalf("Server failed: %v", err)
	}
}
