package service

import (
	"github.com/torpadeka/ay-com/threads-service/internal/logger"
	"github.com/torpadeka/ay-com/threads-service/internal/rabbitmq"
	"github.com/torpadeka/ay-com/threads-service/internal/repository"
	"github.com/torpadeka/ay-com/threads-service/proto"
)

type ThreadsService struct {
	proto.UnimplementedThreadServiceServer
	repo     *repository.ThreadRepository
	logger   *logger.Logger
	rabbitMQ *rabbitmq.RabbitMQClient
}

func NewThreadsService(repo *repository.ThreadRepository, logger *logger.Logger, rabbitMQURL, rabbitMQQueue string) (*ThreadsService, error) {
	rabbitMQClient, err := rabbitmq.NewRabbitMQClient(rabbitMQURL, rabbitMQQueue, logger)
	if err != nil {
		logger.Error("Failed to initialize RabbitMQ client: " + err.Error())
		return nil, err
	}

	return &ThreadsService{
		repo:     repo,
		logger:   logger,
		rabbitMQ: rabbitMQClient,
	}, nil
}
