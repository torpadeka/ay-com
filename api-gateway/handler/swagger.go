package handler

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type Logger interface {
	Println(v ...interface{})
	Printf(format string, v ...interface{})
}

func ServeSwagger(logger Logger) gin.HandlerFunc {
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
