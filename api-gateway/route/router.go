package route

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/torpadeka/ay-com/api-gateway/handler"
	"github.com/torpadeka/ay-com/api-gateway/model"
)

// SetupRouter initializes the Gin router with routes and middleware
func SetupRouter(config model.Config, logger model.Logger) *gin.Engine {
	r := gin.Default()

	// Apply CORS middleware
	r.Use(CORSMiddleware(config.CORSAllowedOrigins))

	// Routes
	r.GET("/health", handler.HealthHandler(logger))
	r.GET("/swagger.yaml", handler.ServeSwagger(logger))
	r.POST("/api/predict_spam", handler.Authenticate(config, logger), handler.PredictSpamHandler(config, logger, http.DefaultClient))

	return r
}
