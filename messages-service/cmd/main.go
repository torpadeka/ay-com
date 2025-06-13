package main

import (
	"net"
	"net/http"
	"os"
	"strconv"

	gws "github.com/gorilla/websocket" // Alias for gorilla/websocket
	"github.com/torpadeka/ay-com/messages-service/internal/db"
	"github.com/torpadeka/ay-com/messages-service/internal/logger"
	"github.com/torpadeka/ay-com/messages-service/internal/repository"
	"github.com/torpadeka/ay-com/messages-service/internal/service"
	"github.com/torpadeka/ay-com/messages-service/internal/websocket"
	"github.com/torpadeka/ay-com/messages-service/proto"
	"google.golang.org/grpc"
)

func main() {
	logger := logger.NewLogger()
	logger.Info("Starting Messages microservice...")

	// Load environment variables
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		logger.Error("DATABASE_URL not set")
		os.Exit(1)
	}
	portStr := os.Getenv("PORT")
	if portStr == "" {
		logger.Error("PORT not set")
		os.Exit(1)
	}
	// Validate that portStr is a valid integer
	if _, err := strconv.Atoi(portStr); err != nil {
		logger.Error("Invalid PORT: " + err.Error())
		os.Exit(1)
	}
	wsPortStr := os.Getenv("WS_PORT")
	if wsPortStr == "" {
		wsPortStr = "8081" // Default WebSocket port if not set
		logger.Error("WS_PORT not set, using default: 8081")
	}
	if _, err := strconv.Atoi(wsPortStr); err != nil {
		logger.Error("Invalid WS_PORT: " + err.Error())
		os.Exit(1)
	}

	// Connect to database
	dbConn, err := db.ConnectDB(dsn, logger)
	if err != nil {
		logger.Error("Failed to connect to database: " + err.Error())
		os.Exit(1)
	}

	// Initialize repository
	repo := repository.NewMessageRepository(dbConn, logger)

	// Initialize WebSocket hub
	hub := websocket.NewHub(repo, logger)
	go hub.Run()

	// Initialize service
	svc := service.NewMessagesService(repo, hub, logger) // hub is of type *ws.Hub

	// Start gRPC server
	grpcLis, err := net.Listen("tcp", ":"+portStr)
	if err != nil {
		logger.Error("Failed to listen for gRPC: " + err.Error())
		os.Exit(1)
	}
	grpcServer := grpc.NewServer()
	proto.RegisterMessagesServiceServer(grpcServer, svc)
	logger.Info("Starting gRPC server on port " + portStr)
	go func() {
		if err := grpcServer.Serve(grpcLis); err != nil {
			logger.Error("Failed to serve gRPC: " + err.Error())
			os.Exit(1)
		}
	}()

	// Configure WebSocket upgrader with origin checking
	var upgrader = gws.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			// Implement same-origin policy (example: allow only localhost)
			origin := r.Header.Get("Origin")
			if origin == "http://localhost:8081" || origin == "https://localhost:8081" {
				return true
			}
			logger.Errorf("Origin not allowed: %s", origin)
			return false
		},
	}

	// Start WebSocket server
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		userID := r.URL.Query().Get("user_id")
		chatRoomID := r.URL.Query().Get("chat_room_id")

		userIDInt, err := strconv.Atoi(userID)
		if err != nil {
			logger.Errorf("Invalid user_id: %v", err)
			http.Error(w, "Invalid user_id", http.StatusBadRequest)
			return
		}
		chatRoomIDInt, err := strconv.Atoi(chatRoomID)
		if err != nil {
			logger.Errorf("Invalid chat_room_id: %v", err)
			http.Error(w, "Invalid chat_room_id", http.StatusBadRequest)
			return
		}

		// Upgrade HTTP to WebSocket
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			logger.Errorf("Failed to upgrade to WebSocket: %v", err)
			http.Error(w, "Failed to upgrade to WebSocket", http.StatusInternalServerError)
			return
		}
		defer conn.Close()

		// Handle WebSocket connection
		hub.HandleWebSocket(conn, userIDInt, uint(chatRoomIDInt))
	})

	logger.Info("Starting WebSocket server on port " + wsPortStr)
	if err := http.ListenAndServe(":"+wsPortStr, nil); err != nil {
		logger.Error("Failed to serve WebSocket: " + err.Error())
		os.Exit(1)
	}
}
