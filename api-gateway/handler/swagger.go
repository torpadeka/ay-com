package handler

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/torpadeka/ay-com/api-gateway/model"
)

// ServeSwagger serves the Swagger YAML file
// @Summary Serve Swagger YAML
// @Description Serves the Swagger YAML file for API documentation
// @Tags swagger
// @Produce plain
// @Success 200 {string} string "Swagger YAML file"
// @Failure 404 {string} string "Swagger file not found"
// @Router /swagger.yaml [get]
func ServeSwagger(logger model.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Use project-root-relative path to swagger.yaml
		swaggerPath := filepath.Join("..", "swagger.yaml") // Adjust to project root from handler/
		// Check if file exists
		if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
			logger.Printf("Swagger file not found at %s: %v", swaggerPath, err)
			c.String(http.StatusNotFound, "Swagger file not found")
			return
		}
		c.File(swaggerPath)
	}
}
