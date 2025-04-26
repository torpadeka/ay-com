package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/torpadeka/ay-com/api-gateway/model"
)

// HealthHandler provides a health check endpoint
// @Summary Check API Gateway health
// @Description Returns the health status of the API Gateway
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string "status: healthy"
// @Router /health [get]
func HealthHandler(logger model.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger.Println("Health check requested")
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	}
}
