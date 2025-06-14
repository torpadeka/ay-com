package handler

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/torpadeka/ay-com/api-gateway/model"
	"github.com/torpadeka/ay-com/api-gateway/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type MessagesClient struct {
	client   proto.MessagesServiceClient
	logger   model.Logger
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

	return &MessagesClient{
		client:   proto.NewMessagesServiceClient(conn),
		logger:   logger,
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
// @Description  Sends a message to an existing chat room.
// @Tags         Chat
// @Accept       json
// @Produce      json
// @Param        request  body  proto.SendMessageRequest  true  "Message details"
// @Success      200  {object}  proto.SendMessageResponse  "Message sent successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/chat/send [post]
func (mc *MessagesClient) SendMessageHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.SendMessageRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.UserId == "" || req.ChatRoomId == "" || req.Content == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id, chat_room_id, and content are required"})
			return
		}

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
