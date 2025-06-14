package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/torpadeka/ay-com/api-gateway/model"
)

// Custom claims structure to include isAdmin
type CustomClaims struct {
	IsAdmin bool `json:"isAdmin"`
	jwt.RegisteredClaims
}

// Authenticate validates the JWT token and sets it in the context
func Authenticate(config model.Config, logger model.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		tokenStr := ""

		if authHeader == "" {
			// Check for token in query parameters
			tokenStr = c.Query("token")
			if tokenStr == "" {
				logger.Errorf("Missing Authorization header and token query parameter")
				respondWithError(c, http.StatusUnauthorized, "Missing Authorization header or token")
				return
			}
		} else {
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				logger.Errorf("Invalid Authorization header format")
				respondWithError(c, http.StatusUnauthorized, "Invalid Authorization header")
				return
			}
			tokenStr = parts[1]
		}

		token, err := jwt.ParseWithClaims(tokenStr, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(config.JWTSecret), nil
		})

		if err != nil {
			logger.Errorf("Invalid JWT: %v", err)
			respondWithError(c, http.StatusUnauthorized, "Invalid JWT")
			return
		}

		if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
			c.Set("userClaims", claims)
			logger.Infof("JWT validated successfully")
			c.Next()
		} else {
			logger.Errorf("Invalid JWT claims: %v", err)
			respondWithError(c, http.StatusUnauthorized, "Invalid JWT claims")
			return
		}
	}
}

// AdminMiddleware checks if the user is an admin
func AdminMiddleware(config model.Config, logger model.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// First, authenticate the request
		authenticate := Authenticate(config, logger)
		authenticate(c)
		if c.IsAborted() {
			return
		}

		// Retrieve claims from context
		claims, exists := c.Get("userClaims")
		if !exists {
			logger.Errorf("User claims not found in context")
			respondWithError(c, http.StatusInternalServerError, "Internal server error")
			c.Abort()
			return
		}

		customClaims, ok := claims.(*CustomClaims)
		if !ok {
			logger.Errorf("Invalid claims type")
			respondWithError(c, http.StatusInternalServerError, "Internal server error")
			c.Abort()
			return
		}

		// Check if the user is an admin
		if !customClaims.IsAdmin {
			logger.Errorf("Access denied: User is not an admin")
			respondWithError(c, http.StatusForbidden, "Access denied: Admin role required")
			c.Abort()
			return
		}

		logger.Infof("Admin access granted for user")
		c.Next()
	}
}

// respondWithError sends a standardized JSON error response
func respondWithError(c *gin.Context, code int, message string) {
	c.AbortWithStatusJSON(code, gin.H{"error": message})
}
