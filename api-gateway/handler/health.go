package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/torpadeka/ay-com/api-gateway/model"
)

// HealthHandler provides a health check endpoint
func HealthHandler(logger model.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger.Println("Health check requested")
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	}
}
