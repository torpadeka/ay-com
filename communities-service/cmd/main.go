package main

import (
	"fmt"
	"os"
	"strconv"

	"net"

	"github.com/torpadeka/ay-com/communities-service/internal/db"
	"github.com/torpadeka/ay-com/communities-service/internal/logger"
	"github.com/torpadeka/ay-com/communities-service/internal/repository"
	"github.com/torpadeka/ay-com/communities-service/internal/service"
	"github.com/torpadeka/ay-com/communities-service/proto"
	"google.golang.org/grpc"
)

func main() {
	logger := logger.NewLogger()
	logger.Info("Starting Communities microservice...")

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

	// Connect to database
	dbConn, err := db.ConnectDB(dsn, logger)
	if err != nil {
		logger.Error("Failed to connect to database: " + err.Error())
		os.Exit(1)
	}

	rabbitmqHost := os.Getenv("RABBITMQ_HOST")
	rabbitmqPort := os.Getenv("RABBITMQ_PORT")

	rabbitURL := fmt.Sprintf("amqp://%s:%s@%s:%s/", "guest", "guest", rabbitmqHost, rabbitmqPort)

	// Initialize repository and service
	repo := repository.NewCommunityRepository(dbConn, logger)
	svc, svcErr := service.NewCommunitiesService(repo, logger, rabbitURL, "thread_queue")

	// Start gRPC server
	lis, err := net.Listen("tcp", ":"+portStr)
	if err != nil {
		logger.Error("Failed to listen: " + err.Error())
		os.Exit(1)
	}
	grpcServer := grpc.NewServer()
	proto.RegisterCommunitiesServiceServer(grpcServer, svc)
	logger.Info("Starting gRPC server on port " + portStr)
	if err := grpcServer.Serve(lis); err != nil {
		logger.Error("Failed to serve: " + err.Error())
		os.Exit(1)
	}

	if svcErr != nil {
		logger.Error("Failed to serve: " + err.Error())
		os.Exit(1)
	}
}
