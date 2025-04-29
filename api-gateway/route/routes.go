package route

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/torpadeka/ay-com/api-gateway/handler"
	"github.com/torpadeka/ay-com/api-gateway/model"
)

func SetupRoutes(config model.Config, logger model.Logger) *gin.Engine {
	r := gin.Default()

	// Apply CORS middleware
	r.Use(CORSMiddleware(config.CORSAllowedOrigins))

	// Initialize UsersClient to connect to Users microservice
	usersServiceAddr := os.Getenv("USERS_SERVICE_ADDR")
	usersClient, err := handler.NewUsersClient(usersServiceAddr, logger, config) // Pass config
	if err != nil {
		logger.Errorf("Failed to connect to Users service: %v", err)
		panic(err)
	}

	// Swagger UI
	r.GET("/swagger", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API Routes
	r.GET("/swagger.yaml", handler.ServeSwagger(logger))

	// Public User Routes
	r.GET("/api/user/token", usersClient.GetUserHandler())
	r.POST("/api/register", usersClient.RegisterHandler())
	r.POST("/api/login", usersClient.LoginHandler())
	r.POST("/api/verify", usersClient.VerifyHandler())
	r.POST("/api/resend", usersClient.ResendVerificationCodeHandler())
	r.POST("/api/check-availability", usersClient.CheckAvailabilityHandler())
	r.POST("/api/forgot-password/security-question", usersClient.GetSecurityQuestionHandler())
	r.POST("/api/forgot-password/validate-answer", usersClient.ValidateSecurityAnswerHandler())
	r.POST("/api/forgot-password/reset", usersClient.ResetPasswordHandler())

	// Protected Routes
	protected := r.Group("/api")
	protected.Use(handler.Authenticate(config, logger))
	protected.POST("/predict_spam", handler.PredictSpam(config, logger, http.DefaultClient))

	return r
}
