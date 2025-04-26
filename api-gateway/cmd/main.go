package main

import (
	"log"
	"os"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "github.com/torpadeka/ay-com/api-gateway/docs" // Import generated Swagger docs
	"github.com/torpadeka/ay-com/api-gateway/model"
	"github.com/torpadeka/ay-com/api-gateway/route"
	"github.com/torpadeka/ay-com/api-gateway/util"
)

// @title AY.com API Gateway
// @version 1.0
// @description This is the API Gateway for AY.com, proxying requests to microservices like spaym-detection.
// @host localhost:8080
// @BasePath /

// @Summary Register a new user
// @Description Register a new user with the provided details
// @Tags Users
// @Accept json
// @Produce json
// @Param user body proto.RegisterRequest true "User registration details"
// @Success 200 {object} map[string]string "userId and verificationCode"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/register [post]

// @Summary Login a user
// @Description Login a user with email and password
// @Tags Users
// @Accept json
// @Produce json
// @Param credentials body proto.LoginRequest true "User login credentials"
// @Success 200 {object} map[string]string "accessToken and refreshToken"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /api/login [post]

func main() {
	// Initialize logger
	logger := log.New(os.Stdout, "[API-Gateway] ", log.Ldate|log.Ltime|log.Lshortfile)

	// Load configuration
	config := model.Config{
		SpaymDetectionURL:  util.GetSpaymDetectionURL(),
		JWTSecret:          util.GetEnv("JWT_SECRET", "fallback-default-key"),
		Env:                util.GetEnv("ENV", "development"),
		CORSAllowedOrigins: util.GetCORSAllowedOrigins(),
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
	router := route.SetupRoutes(config, logger)

	// Serve Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Start server
	port := util.GetEnv("PORT", "8080")
	logger.Printf("Listening on port %s", port)
	if err := router.Run(":" + port); err != nil {
		logger.Fatalf("Server failed: %v", err)
	}
}
