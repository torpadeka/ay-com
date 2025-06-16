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

	r.Use(CORSMiddleware(config.CORSAllowedOrigins))

	usersServiceAddr := os.Getenv("USERS_SERVICE_ADDR")
	usersClient, err := handler.NewUsersClient(usersServiceAddr, logger, config)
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

	messagesServiceAddr := os.Getenv("MESSAGES_SERVICE_ADDR")
	messagesClient, err := handler.NewMessagesClient(messagesServiceAddr, logger, config)
	if err != nil {
		logger.Errorf("Failed to connect to Messages service: %v", err)
		panic(err)
	}

	usersClient.SetupGoogleOauth(config)

	r.GET("/swagger", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.GET("/swagger.yaml", handler.ServeSwagger(logger))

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

	protected := r.Group("/api")
	protected.Use(handler.Authenticate(config, logger))

	protected.POST("/user/update", usersClient.UpdateUserProfileHandler(config))
	protected.GET("/user/token", usersClient.GetUserHandler())
	protected.GET("/user/:user_id", usersClient.GetUserByIdHandler())
	protected.GET("/user/top", usersClient.GetTopUsersByFollowersHandler())
	protected.POST("/logout", usersClient.LogoutHandler(config))
	protected.POST("/predict-spam", handler.PredictSpam(config, logger, http.DefaultClient))
	protected.POST("/complete-google-user-data", usersClient.CompleteGoogleUserDataHandler(config))
	protected.GET("/user/:user_id/followers", usersClient.GetFollowersHandler())
	protected.GET("/user/:user_id/following", usersClient.GetFollowingHandler())
	protected.POST("/follow", usersClient.FollowUserHandler())
	protected.POST("/unfollow", usersClient.UnfollowUserHandler())
	protected.POST("/check-follow", usersClient.CheckFollowStatusHandler())
	protected.GET("/user/username/:username", usersClient.GetUserByUsernameHandler())
	protected.GET("/user/search", usersClient.SearchUsersHandler())
	protected.GET("/users/explore", usersClient.ExploreUsersHandler())

	protected.GET("/threads/explore", threadsClient.ExploreThreadsHandler())
	protected.POST("/threads/create", threadsClient.CreateThreadHandler())
	protected.POST("/threads/reply", threadsClient.CreateReplyHandler())
	protected.POST("/threads/repost", threadsClient.CreateRepostHandler())
	protected.POST("/threads/unrepost", threadsClient.UnrepostThreadHandler())
	protected.POST("/threads/like", threadsClient.LikeThreadHandler())
	protected.POST("/threads/poll/vote", threadsClient.CastPollVoteHandler())
	protected.POST("/threads/unlike", threadsClient.UnlikeThreadHandler())
	protected.POST("/threads/bookmark", threadsClient.BookmarkThreadHandler())
	protected.GET("/threads/bookmarks", threadsClient.GetBookmarkedThreadsHandler())
	protected.POST("/threads/unbookmark", threadsClient.UnbookmarkThreadHandler())
	protected.DELETE("/threads/delete", threadsClient.DeleteThreadHandler())
	protected.POST("/threads/pin", threadsClient.PinThreadHandler())
	protected.POST("/threads/unpin", threadsClient.UnpinThreadHandler())
	protected.POST("/threads/categories", threadsClient.CreateCategoryHandler())
	protected.GET("/threads/categories", threadsClient.GetCategoriesHandler())
	protected.PUT("/threads/categories/:id", threadsClient.UpdateCategoryHandler())
	protected.DELETE("/threads/categories/:id", threadsClient.DeleteCategoryHandler())
	protected.GET("/threads/:thread_id", threadsClient.GetThreadHandler())
	protected.GET("/threads", threadsClient.GetThreadsHandler())
	protected.GET("/threads/:thread_id/replies", threadsClient.GetRepliesHandler())
	protected.GET("/threads/:thread_id/media", threadsClient.GetThreadMediaHandler())
	protected.GET("/threads/trending-hashtags", threadsClient.GetTrendingHashtagsHandler())
	protected.GET("/threads/replies", threadsClient.GetReplyThreadsHandler())
	protected.GET("/threads/liked", threadsClient.GetLikedThreadsHandler())
	protected.GET("/threads/hashtag", threadsClient.GetThreadsByHashtagHandler())

	protected.POST("/communities/create", communitiesClient.CreateCommunityHandler())
	protected.GET("/communities/:community_id", communitiesClient.GetCommunityHandler())
	protected.GET("/communities", communitiesClient.GetUserCommunitiesHandler())
	protected.GET("/communities/search", communitiesClient.SearchCommunitiesHandler())
	protected.GET("/communities/:community_id/members", communitiesClient.ListCommunityMembersHandler())
	protected.POST("/communities/:community_id/members/:user_id/role", communitiesClient.UpdateMemberRoleHandler())
	protected.POST("/communities/:community_id/join/:user_id", communitiesClient.CreateJoinRequestHandler())
	protected.GET("/communities/:community_id/join-requests", communitiesClient.ListJoinRequestsHandler())
	protected.POST("/communities/:community_id/join-requests/:request_id", communitiesClient.UpdateJoinRequestHandler())
	protected.GET("/communities/categories", communitiesClient.ListCommunityCategoriesHandler())
	protected.POST("/communities/categories", communitiesClient.CreateCommunityCategoryHandler())
	protected.PUT("/communities/categories/:id", communitiesClient.UpdateCommunityCategoryHandler())
	protected.DELETE("/communities/categories/:id", communitiesClient.DeleteCommunityCategoryHandler())

	adminProtected := protected.Group("/communities")
	adminProtected.Use(handler.AdminMiddleware(config, logger))
	adminProtected.POST("/:community_id/status", communitiesClient.UpdateCommunityStatusHandler())

	// Messages Microservice Routes
	protected.POST("/chat/rooms", messagesClient.CreateChatRoomHandler())
	protected.POST("/chat/send", messagesClient.SendMessageHandler())
	protected.POST("/chat/unsend/:message_id", messagesClient.UnsendMessageHandler())
	protected.POST("/chat/rooms/:room_id/participants", messagesClient.AddParticipantHandler())
	protected.POST("/chat/rooms/:room_id/participants/:user_id", messagesClient.RemoveParticipantHandler())
	protected.GET("/chat/rooms/:room_id/messages", messagesClient.GetMessagesHandler())
	protected.GET("/chat/rooms/:room_id/participants", messagesClient.GetChatRoomParticipantsHandler())
	protected.GET("/chat/rooms/user", messagesClient.GetUserChatRoomsHandler())
	protected.GET("/chat/search/:room_id", messagesClient.SearchMessagesHandler())

	// WebSocket endpoint for real-time chat
	protected.GET("/chat/ws", func(c *gin.Context) {
		messagesClient.HandleWebSocket(c)
	})

	return r
}
