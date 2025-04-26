package main

import (
	"net"

	"github.com/torpadeka/ay-com/users-service/internal/config"
	"github.com/torpadeka/ay-com/users-service/internal/db"
	"github.com/torpadeka/ay-com/users-service/internal/logger"
	"github.com/torpadeka/ay-com/users-service/internal/repository"
	"github.com/torpadeka/ay-com/users-service/internal/service"
	"github.com/torpadeka/ay-com/users-service/proto"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.LoadConfig()
	log := logger.NewLogger()

	// Connect to PostgreSQL
	dbConn, err := db.ConnectDB(cfg.DatabaseURL, log)
	if err != nil {
		log.Error("Failed to connect to database: " + err.Error())
		return
	}

	// Set up gRPC server
	lis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Error("Failed to listen: " + err.Error())
		return
	}

	userRepo := repository.NewUserRepository(dbConn)
	userService := service.NewUserService(userRepo, log, cfg.JWTSecret)

	grpcServer := grpc.NewServer()
	proto.RegisterUsersServiceServer(grpcServer, userService)

	log.Info("Starting gRPC server on port " + cfg.Port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Error("Failed to serve: " + err.Error())
	}
}
