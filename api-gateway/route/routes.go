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

		threadsServiceAddr := os.Getenv("THREADS_SERVICE_ADDR")
		threadsClient, err := handler.NewThreadsClient(threadsServiceAddr, logger, config)
		if err != nil {
			logger.Errorf("Failed to connect to Threads service: %v", err)
			panic(err)
		}

		communitiesServiceAddr := os.Getenv("COMMUNITIES_SERVICE_ADDR")
		communitiesClient, err := handler.NewCommunitiesClient(communitiesServiceAddr, logger, config)
		if err != nil {
			logger.Errorf("Failed to connect to Communities service: %v", err)
			panic(err)
		}

		// Setup Google OAuth for users service client
		usersClient.SetupGoogleOauth(config)

		// Swagger UI
		r.GET("/swagger", ginSwagger.WrapHandler(swaggerFiles.Handler))

		// API Routes
		r.GET("/swagger.yaml", handler.ServeSwagger(logger))

		// Public User Routes
		r.POST("/api/register", usersClient.RegisterHandler(config))
		r.POST("/api/login", usersClient.LoginHandler(config))

		r.POST("/api/verify", usersClient.VerifyHandler())
		r.POST("/api/resend", usersClient.ResendVerificationCodeHandler())

		r.POST("/api/check-availability", usersClient.CheckAvailabilityHandler())

		r.POST("/api/forgot-password/security-question", usersClient.GetSecurityQuestionHandler())
		r.POST("/api/forgot-password/validate-answer", usersClient.ValidateSecurityAnswerHandler())
		r.POST("/api/forgot-password/reset", usersClient.ResetPasswordHandler())

		r.GET("/api/google/login", usersClient.GoogleLoginHandler())
		r.GET("/api/google/callback", usersClient.GoogleCallbackHandler(config))

		r.GET("/api/session", usersClient.GetSessionHandler())
		r.POST("/api/refresh-token", usersClient.RefreshTokenHandler())

		// Protected Routes
		protected := r.Group("/api")
		protected.Use(handler.Authenticate(config, logger))

		// Protected User Routes
		protected.GET("/user/token", usersClient.GetUserHandler())
		protected.GET("/user/:user_id", usersClient.GetUserByIdHandler())
		protected.POST("/logout", usersClient.LogoutHandler(config))
		protected.POST("/predict-spam", handler.PredictSpam(config, logger, http.DefaultClient))
		protected.POST("/complete-google-user-data", usersClient.CompleteGoogleUserDataHandler(config))

		// Protected Thread Routes
		protected.POST("/threads/create", threadsClient.CreateThreadHandler())
		protected.POST("/threads/reply", threadsClient.CreateReplyHandler())
		protected.POST("/threads/repost", threadsClient.CreateRepostHandler())
		protected.POST("/threads/like", threadsClient.LikeThreadHandler())
		protected.POST("/threads/poll/vote", threadsClient.CastPollVoteHandler())
		protected.POST("/threads/unlike", threadsClient.UnlikeThreadHandler())
		protected.POST("/threads/bookmark", threadsClient.BookmarkThreadHandler())
		protected.POST("/threads/unbookmark", threadsClient.UnbookmarkThreadHandler())
		protected.DELETE("/threads/:threadId", threadsClient.DeleteThreadHandler())
		protected.POST("/threads/pin", threadsClient.PinThreadHandler())
		protected.POST("/threads/unpin", threadsClient.UnpinThreadHandler())

		protected.GET("/threads/:threadId", threadsClient.GetThreadHandler())
		protected.GET("/threads", threadsClient.GetThreadsHandler())
		protected.GET("/threads/:threadId/replies", threadsClient.GetRepliesHandler())
		protected.GET("/threads/:threadId/media", threadsClient.GetThreadMediaHandler())

		// Protected Community Routes
		protected.POST("/communities/create", communitiesClient.CreateCommunityHandler())                                    // Create a new community
		protected.GET("/communities/:community_id", communitiesClient.GetCommunityHandler())                                 // Get a specific community
		protected.GET("/communities", communitiesClient.GetUserCommunitiesHandler())                                         // List communities (e.g., joined, pending, approved)
		protected.GET("/communities/search", communitiesClient.SearchCommunitiesHandler())                                   // Search communities
		protected.GET("/communities/:community_id/members", communitiesClient.ListCommunityMembersHandler())                 // List community members
		protected.POST("/communities/:community_id/members/:user_id/role", communitiesClient.UpdateMemberRoleHandler())      // Update member role (e.g., promote to moderator)
		protected.POST("/communities/:community_id/join/:user_id", communitiesClient.CreateJoinRequestHandler())             // Create join request for a user
		protected.GET("/communities/:community_id/join-requests", communitiesClient.ListJoinRequestsHandler())               // List join requests for a community
		protected.POST("/communities/:community_id/join-requests/:request_id", communitiesClient.UpdateJoinRequestHandler()) // Update join request (approve/reject)
		protected.GET("/communities/categories", communitiesClient.ListCommunityCategoriesHandler())                         // List community categories
		protected.POST("/communities/categories", communitiesClient.CreateCommunityCategoryHandler())                        // Create community category
		protected.PUT("/communities/categories/:id", communitiesClient.UpdateCommunityCategoryHandler())                     // Update community category
		protected.DELETE("/communities/categories/:id", communitiesClient.DeleteCommunityCategoryHandler())                  // Delete community category

		adminProtected := protected.Group("/communities")
		adminProtected.Use(handler.AdminMiddleware(config, logger)) // Define AdminMiddleware to check for admin role
		adminProtected.POST("/:community_id/status", communitiesClient.UpdateCommunityStatusHandler())

		return r
	}
