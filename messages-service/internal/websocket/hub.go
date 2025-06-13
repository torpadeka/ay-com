package websocket

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/torpadeka/ay-com/messages-service/internal/logger"
	"github.com/torpadeka/ay-com/messages-service/internal/repository"
	"github.com/torpadeka/ay-com/messages-service/proto"
)

type Hub struct {
	clients    map[uint]map[*Client]bool
	broadcast  chan *proto.Message // Already defined as chan *proto.Message
	register   chan *Client
	unregister chan *Client
	repo       *repository.MessageRepository
	logger     *logger.Logger
	mu         sync.RWMutex
}

// Add a method to send messages to the broadcast channel
func (h *Hub) BroadcastMessage(message *proto.Message) {
	h.broadcast <- message
}

type Client struct {
	conn       *websocket.Conn
	userID     int
	chatRoomID uint
	send       chan *proto.Message
}

func NewHub(repo *repository.MessageRepository, logger *logger.Logger) *Hub {
	return &Hub{
		clients:    make(map[uint]map[*Client]bool),
		broadcast:  make(chan *proto.Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		repo:       repo,
		logger:     logger,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if _, ok := h.clients[client.chatRoomID]; !ok {
				h.clients[client.chatRoomID] = make(map[*Client]bool)
			}
			h.clients[client.chatRoomID][client] = true
			h.mu.Unlock()
			h.logger.Infof("Client registered: user_id=%d, chat_room_id=%d", client.userID, client.chatRoomID)

		case client := <-h.unregister:
			h.mu.Lock()
			if clients, ok := h.clients[client.chatRoomID]; ok {
				delete(clients, client)
				if len(clients) == 0 {
					delete(h.clients, client.chatRoomID)
				}
			}
			h.mu.Unlock()
			close(client.send)
			h.logger.Infof("Client unregistered: user_id=%d, chat_room_id=%d", client.userID, client.chatRoomID)

		case message := <-h.broadcast:
			h.mu.RLock()
			chatRoomID, err := strconv.ParseUint(message.ChatRoomId, 10, 32)
			if err != nil {
				h.logger.Errorf("Invalid chatRoomId: %v, skipping broadcast", err)
				h.mu.RUnlock()
				continue
			}
			if clients, ok := h.clients[uint(chatRoomID)]; ok {
				for client := range clients {
					select {
					case client.send <- message:
					default:
						close(client.send)
						delete(clients, client)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) HandleWebSocket(conn *websocket.Conn, userID int, chatRoomID uint) {
	client := &Client{
		conn:       conn,
		userID:     userID,
		chatRoomID: chatRoomID,
		send:       make(chan *proto.Message),
	}

	h.register <- client

	go client.writeMessages(h)
	client.readMessages(h)
}

func (c *Client) writeMessages(h *Hub) {
	defer func() {
		c.conn.Close()
		h.unregister <- c
	}()

	for message := range c.send {
		err := c.conn.WriteJSON(message)
		if err != nil {
			h.logger.Errorf("WebSocket write error: %v", err)
			return
		}
	}
}

func (c *Client) readMessages(h *Hub) {
	defer func() {
		h.unregister <- c
		c.conn.Close()
	}()

	for {
		var req proto.JoinChatRoomRequest
		err := c.conn.ReadJSON(&req)
		if err != nil {
			h.logger.Errorf("WebSocket read error: %v", err)
			return
		}

		if req.Content != "" {
			messageID, createdAt, err := h.repo.SaveMessage(context.Background(), c.userID, c.chatRoomID, req.Content, req.MediaUrls)
			if err != nil {
				h.logger.Errorf("Failed to save message: %v", err)
				continue
			}

			msg := &proto.Message{
				Id:         fmt.Sprint(messageID),
				UserId:     fmt.Sprint(c.userID),
				ChatRoomId: fmt.Sprint(c.chatRoomID),
				Content:    req.Content,
				MediaUrls:  req.MediaUrls,
				CreatedAt:  createdAt.Format(time.RFC3339),
			}
			h.broadcast <- msg // Use the unexported broadcast channel directly
		}
	}
}
