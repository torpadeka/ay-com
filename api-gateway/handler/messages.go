package handler

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/torpadeka/ay-com/api-gateway/model"
	"github.com/torpadeka/ay-com/api-gateway/proto"
	"github.com/torpadeka/ay-com/api-gateway/storage"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type MessagesClient struct {
	client   proto.MessagesServiceClient
	logger   model.Logger
	supabase *storage.SupabaseStorage
	config   model.Config
	upgrader websocket.Upgrader
}

// NewMessagesClient initializes a new MessagesClient with gRPC connection.
func NewMessagesClient(messagesServiceAddr string, logger model.Logger, config model.Config) (*MessagesClient, error) {
	conn, err := grpc.NewClient(messagesServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Messages service: %v", err)
	}

	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			if r.Host == "localhost:8080" || r.Host == "127.0.0.1:8080" {
				return true
			}
			origin := r.Header.Get("Origin")
			allowed := config.CORSAllowedOrigins
			for _, o := range allowed {
				if origin == o {
					return true
				}
			}
			logger.Errorf("Origin not allowed: %s", origin)
			return false
		},
	}

	supabase, err := storage.NewSupabaseStorage(config.SupabaseUrl, config.SupabaseKey, "ay-com")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Supabase storage: %v", err)
	}

	return &MessagesClient{
		client:   proto.NewMessagesServiceClient(conn),
		logger:   logger,
		supabase: supabase,
		config:   config,
		upgrader: upgrader,
	}, nil
}

// @Summary      Create a new chat room
// @Description  Creates a chat room (1:1 DM or group chat).
// @Tags         Chat
// @Accept       json
// @Produce      json
// @Param        request  body  proto.CreateChatRoomRequest  true  "Chat room details"
// @Success      200  {object}  proto.CreateChatRoomResponse  "Chat room created successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/chat/rooms [post]
func (mc *MessagesClient) CreateChatRoomHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.CreateChatRoomRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.CreatorId == "" || len(req.ParticipantIds) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "creator_id and participant_ids are required"})
			return
		}

		resp, err := mc.client.CreateChatRoom(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Send a message to a chat room
// @Description  Sends a message to an existing chat room with optional file uploads.
// @Tags         Chat
// @Accept       multipart/form-data
// @Produce      json
// @Param        user_id        formData  string  true  "User ID"
// @Param        chat_room_id   formData  string  true  "Chat Room ID"
// @Param        content        formData  string  true  "Message content"
// @Param        files          formData  file    false "Optional files to upload"
// @Success      200  {object}  proto.SendMessageResponse  "Message sent successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/chat/send [post]
func (mc *MessagesClient) SendMessageHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Parse multipart form data with a 10MB limit
		if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
			mc.logger.Errorf("Failed to parse multipart form: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Failed to parse form: %v", err)})
			return
		}

		// Extract form values
		req := proto.SendMessageRequest{
			UserId:     c.Request.FormValue("user_id"),
			ChatRoomId: c.Request.FormValue("chat_room_id"),
			Content:    c.Request.FormValue("content"),
		}

		if req.UserId == "" || req.ChatRoomId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and chat_room_id are required"})
			return
		}

		// Handle file uploads
		form, err := c.MultipartForm()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse multipart form: " + err.Error()})
			return
		}

		var mediaUrls []string
		if files := form.File["files"]; len(files) > 0 {
			for _, file := range files {
				url, err := mc.supabase.UploadChatFile(c.Request.Context(), file, req.ChatRoomId)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload file: " + err.Error()})
					return
				}
				mediaUrls = append(mediaUrls, url)
			}
			req.MediaUrls = mediaUrls
		}

		if req.Content == "" && len(mediaUrls) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "content or files is required!"})
			return
		}

		// Forward to microservice
		resp, err := mc.client.SendMessage(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Add a participant to a chat room
// @Description  Adds a participant to an existing chat room.
// @Tags         Chat
// @Accept       json
// @Produce      json
// @Param        room_id   path  string  true  "Chat room ID"
// @Param        request   body  proto.AddParticipantRequest  true  "Participant details"
// @Success      200  {object}  proto.AddParticipantResponse  "Participant added successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/chat/rooms/{room_id}/participants [post]
func (mc *MessagesClient) AddParticipantHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		roomID := c.Param("room_id")
		if roomID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "room_id is required"})
			return
		}

		var req proto.AddParticipantRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		req.ChatRoomId = roomID // Set the chat_room_id from path param

		if req.UserId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		resp, err := mc.client.AddParticipant(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Remove a participant from a chat room
// @Description  Removes a participant from an existing chat room.
// @Tags         Chat
// @Accept       json
// @Produce      json
// @Param        room_id   path  string  true  "Chat room ID"
// @Param        user_id   path  string  true  "User ID to remove"
// @Param        request   body  proto.RemoveParticipantRequest  true  "Removal details"
// @Success      200  {object}  proto.RemoveParticipantResponse  "Participant removed successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/chat/rooms/{room_id}/participants/{user_id} [post]
func (mc *MessagesClient) RemoveParticipantHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		roomID := c.Param("room_id")
		userID := c.Param("user_id")
		if roomID == "" || userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "room_id and user_id are required"})
			return
		}

		var req proto.RemoveParticipantRequest
		req.ChatRoomId = roomID
		req.UserId = userID
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		resp, err := mc.client.RemoveParticipant(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Get messages from a chat room
// @Description  Retrieves messages from a chat room.
// @Tags         Chat
// @Produce      json
// @Param        room_id   path  string  true  "Chat room ID"
// @Success      200  {object}  gin.H  "List of messages"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing room_id or user_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/chat/rooms/{room_id}/messages [get]
func (mc *MessagesClient) GetMessagesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		roomID := c.Param("room_id")
		userID := c.Query("user_id") // Added user_id as query param
		if roomID == "" || userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "room_id and user_id are required"})
			return
		}

		req := &proto.GetMessagesRequest{
			ChatRoomId: roomID,
			UserId:     userID,
		}

		resp, err := mc.client.GetMessages(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"messages": resp.Messages,
		})
	}
}

func (mc *MessagesClient) HandleWebSocket(c *gin.Context) {
	userID := c.Query("user_id")
	chatRoomID := c.Query("chat_room_id")
	token := c.Query("token")

	if userID == "" || chatRoomID == "" || token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user_id, chat_room_id, and token are required"})
		return
	}

	// Upgrade the incoming connection to WebSocket
	conn, err := mc.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		mc.logger.Errorf("Failed to upgrade to WebSocket: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upgrade to WebSocket"})
		return
	}
	defer conn.Close()

	// Forward to messages-service WebSocket endpoint
	u := url.URL{Scheme: "ws", Host: "localhost:8081", Path: "/ws"}
	u.RawQuery = fmt.Sprintf("user_id=%s&chat_room_id=%s&token=%s", userID, chatRoomID, token)

	backendConn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		mc.logger.Errorf("Failed to connect to messages-service WebSocket: %v", err)
		conn.Close()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to chat service"})
		return
	}
	defer backendConn.Close()

	mc.logger.Debugf("WebSocket proxy established for user_id=%s, chat_room_id=%s", userID, chatRoomID)

	// Proxy messages between client and backend
	errChan := make(chan error, 2)
	go func() {
		defer conn.Close()
		defer backendConn.Close()
		for {
			_, message, err := backendConn.ReadMessage()
			if err != nil {
				errChan <- fmt.Errorf("read from backend: %v", err)
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
				errChan <- fmt.Errorf("write to client: %v", err)
				return
			}
		}
	}()

	go func() {
		defer conn.Close()
		defer backendConn.Close()
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				errChan <- fmt.Errorf("read from client: %v", err)
				return
			}
			if err := backendConn.WriteMessage(websocket.TextMessage, message); err != nil {
				errChan <- fmt.Errorf("write to backend: %v", err)
				return
			}
		}
	}()

	// Wait for an error to close the connection
	<-errChan
}

// @Summary      Get a user's current chat rooms
// @Description  Retrieves a list of chat rooms for a user.
// @Tags         Chat
// @Produce      json
// @Param        user_id    query  string  true  "User ID"
// @Success      200  {object}  gin.H  "List of chat rooms"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/chat/rooms/user [get]
func (mc *MessagesClient) GetUserChatRoomsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Query("user_id")
		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		req := &proto.GetUserChatRoomsRequest{
			UserId: userID,
		}

		resp, err := mc.client.GetUserChatRooms(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"chat_rooms": resp.ChatRooms,
		})
	}
}

// @Summary      Get participants of a chat room
// @Description  Retrieves the list of participant IDs for a chat room.
// @Tags         Chat
// @Produce      json
// @Param        room_id   path  string  true  "Chat room ID"
// @Param        user_id   query  string  true  "User ID"
// @Success      200  {object}  gin.H  "List of participant IDs"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing room_id or user_id"
// @Failure      403  {object}  model.ErrorResponse  "Permission denied - user not a participant"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/chat/rooms/{room_id}/participants [get]
func (mc *MessagesClient) GetChatRoomParticipantsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		roomID := c.Param("room_id")
		userID := c.Query("user_id")
		if roomID == "" || userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "room_id and user_id are required"})
			return
		}

		req := &proto.GetChatRoomParticipantsRequest{
			ChatRoomId: roomID,
			UserId:     userID,
		}

		resp, err := mc.client.GetChatRoomParticipants(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.PermissionDenied:
					c.JSON(http.StatusForbidden, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"participant_ids": resp.ParticipantIds,
			"message":         resp.Message,
		})
	}
}

// @Summary      Unsend a message from a chat room
// @Description  Unsends a message if within 1 minute of sending (only by the sender).
// @Tags         Chat
// @Accept       json
// @Produce      json
// @Param        message_id   path  string  true  "Message ID"
// @Param        user_id      query  string  true  "User ID"
// @Success      200  {object}  proto.UnsendMessageResponse  "Message unsent successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      403  {object}  model.ErrorResponse  "Permission denied - not the sender or time limit exceeded"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/chat/messages/{message_id}/unsend [post]
func (mc *MessagesClient) UnsendMessageHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		messageID := c.Param("message_id")
		userID := c.Query("user_id")
		if messageID == "" || userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "message_id and user_id are required"})
			return
		}

		req := &proto.UnsendMessageRequest{
			MessageId: messageID,
			UserId:    userID,
		}

		resp, err := mc.client.UnsendMessage(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.PermissionDenied:
					c.JSON(http.StatusForbidden, gin.H{"error": st.Message()})
				case codes.FailedPrecondition:
					c.JSON(http.StatusForbidden, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Search messages in a chat room
// @Description  Searches for messages containing the given query in a chat room.
// @Tags         Chat
// @Produce      json
// @Param        room_id    path  string  true  "Chat room ID"
// @Param        user_id    query  string  true  "User ID"
// @Param        search_query  query  string  true  "Search query"
// @Success      200  {object}  gin.H  "List of matching messages"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing parameters"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/chat/rooms/{room_id}/search [get]
func (mc *MessagesClient) SearchMessagesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		roomID := c.Param("room_id")
		userID := c.Query("user_id")
		searchQuery := c.Query("search_query")
		if roomID == "" || userID == "" || searchQuery == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "room_id, user_id, and search_query are required"})
			return
		}

		req := &proto.SearchMessagesRequest{
			ChatRoomId:  roomID,
			UserId:      userID,
			SearchQuery: searchQuery,
		}

		resp, err := mc.client.SearchMessages(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"messages": resp.Messages,
		})
	}
}
