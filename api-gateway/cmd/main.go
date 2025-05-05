package main

import (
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
// @description This is the API Gateway for AY.com, proxying requests to microservices.
// @host localhost:8080
// @BasePath /

func main() {
	// Initialize logger
	logger := model.NewLogger()

	// Load configuration
	config := model.Config{
		SpaymDetectionURL:  util.GetSpaymDetectionURL(),
		JWTSecret:          util.GetEnv("JWT_SECRET", "fallback-default-key"),
		Env:                util.GetEnv("ENV", "development"),
		CORSAllowedOrigins: util.GetCORSAllowedOrigins(),
		SupabaseUrl:        util.GetEnv("SUPABASE_URL", ""),
		SupabaseKey:        util.GetEnv("SUPABASE_KEY", ""),
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
		FrontendURL:        os.Getenv("FRONTEND_URL"),
		CaptchaSecretKey:   os.Getenv("CAPTCHA_SECRET_KEY"),
	}

	logger.Infof("Starting API Gateway...")
	logger.Infof("Using Spaym Detection URL: %s", config.SpaymDetectionURL)
	logger.Infof("CORS Allowed Origins: %v", config.CORSAllowedOrigins)

	// Initialize router
	router := route.SetupRoutes(config, logger)

	// Serve Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Start server
	port := util.GetEnv("PORT", "8080")
	logger.Infof("Listening on port %s", port)
	if err := router.Run(":" + port); err != nil {
		logger.Errorf("Server failed: %v", err)
	}
}
