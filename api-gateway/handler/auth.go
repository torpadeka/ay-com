package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/torpadeka/ay-com/api-gateway/model"
)

// Authenticate validates JWT tokens
func Authenticate(config model.Config, logger model.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			logger.Println("Missing Authorization header")
			respondWithError(c, http.StatusUnauthorized, "Missing Authorization header")
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			logger.Println("Invalid Authorization header format")
			respondWithError(c, http.StatusUnauthorized, "Invalid Authorization header")
			return
		}

		tokenStr := parts[1]
		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(config.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			logger.Printf("Invalid JWT: %v", err)
			respondWithError(c, http.StatusUnauthorized, "Invalid JWT")
			return
		}

		logger.Println("JWT validated successfully")
		c.Next()
	}
}

// respondWithError sends a standardized JSON error response
func respondWithError(c *gin.Context, code int, message string) {
	c.AbortWithStatusJSON(code, gin.H{"error": message})
}
