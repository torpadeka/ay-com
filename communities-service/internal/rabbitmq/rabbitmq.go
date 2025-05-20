// users-service/internal/rabbitmq/rabbitmq.go
package rabbitmq

import (
	"encoding/json"

	"github.com/rabbitmq/amqp091-go"
	"github.com/torpadeka/ay-com/communities-service/internal/logger"
)

type RabbitMQClient struct {
	conn    *amqp091.Connection
	channel *amqp091.Channel
	logger  *logger.Logger
	queue   string
}

func NewRabbitMQClient(rabbitMQURL, queue string, logger *logger.Logger) (*RabbitMQClient, error) {
	conn, err := amqp091.Dial(rabbitMQURL)
	if err != nil {
		logger.Error("Failed to connect to RabbitMQ: " + err.Error())
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		logger.Error("Failed to open a channel: " + err.Error())
		conn.Close()
		return nil, err
	}

	// Declare the queue
	_, err = ch.QueueDeclare(
		queue, // queue name
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		logger.Error("Failed to declare queue: " + err.Error())
		ch.Close()
		conn.Close()
		return nil, err
	}

	return &RabbitMQClient{
		conn:    conn,
		channel: ch,
		logger:  logger,
		queue:   queue,
	}, nil
}

func (c *RabbitMQClient) Close() {
	c.channel.Close()
	c.conn.Close()
}

func (c *RabbitMQClient) Publish(message interface{}) error {
	body, err := json.Marshal(message)
	if err != nil {
		c.logger.Error("Failed to marshal message: " + err.Error())
		return err
	}

	err = c.channel.Publish(
		"",      // exchange
		c.queue, // routing key (queue name)
		false,   // mandatory
		false,   // immediate
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		c.logger.Error("Failed to publish message: " + err.Error())
		return err
	}

	c.logger.Info("Message published to queue: " + c.queue)
	return nil
}
