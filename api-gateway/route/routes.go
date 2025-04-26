package route

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/torpadeka/ay-com/api-gateway/handler"
	"github.com/torpadeka/ay-com/api-gateway/model"
)

func SetupRouter(config model.Config, logger model.Logger) *gin.Engine {
	r := gin.Default()

	// Apply CORS middleware
	r.Use(CORSMiddleware(config.CORSAllowedOrigins))

	// Swagger UI
	r.GET("/swagger", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API Routes
	r.GET("/health", handler.HealthHandler(logger))
	r.GET("/swagger.yaml", handler.ServeSwagger(logger))
	r.POST("/api/predict_spam", handler.Authenticate(config, logger), handler.PredictSpam(config, logger, http.DefaultClient))

	return r
}
