package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"gopkg.in/gomail.v2"
)

type EmailMessage struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type EmailWorker struct {
	rabbitMQURL  string
	queue        string
	smtpHost     string
	smtpPort     int
	smtpUsername string
	smtpPassword string
}

func NewEmailWorker(rabbitMQURL, queue, smtpHost string, smtpPort int, smtpUsername, smtpPassword string) *EmailWorker {
	return &EmailWorker{
		rabbitMQURL:  rabbitMQURL,
		queue:        queue,
		smtpHost:     smtpHost,
		smtpPort:     smtpPort,
		smtpUsername: smtpUsername,
		smtpPassword: smtpPassword,
	}
}

func (w *EmailWorker) connectWithRetries(retries int, delay time.Duration) (*amqp091.Connection, *amqp091.Channel, error) {
	var conn *amqp091.Connection
	var ch *amqp091.Channel
	var err error

	for i := 0; i < retries; i++ {
		log.Printf("RabbitMQ connection attempt %d/%d", i+1, retries)
		conn, err = amqp091.Dial(w.rabbitMQURL)
		if err != nil {
			log.Printf("Failed to connect to RabbitMQ: %v. Retrying in %v...", err, delay)
			time.Sleep(delay)
			continue
		}

		ch, err = conn.Channel()
		if err != nil {
			log.Printf("Failed to open a channel: %v. Retrying in %v...", err, delay)
			conn.Close()
			time.Sleep(delay)
			continue
		}

		// Declare the queue
		_, err = ch.QueueDeclare(
			w.queue, // queue name
			true,    // durable
			false,   // auto-delete
			false,   // exclusive
			false,   // no-wait
			nil,     // args
		)
		if err != nil {
			log.Printf("Failed to declare queue: %v. Retrying in %v...", err, delay)
			ch.Close()
			conn.Close()
			time.Sleep(delay)
			continue
		}

		log.Println("Successfully connected to RabbitMQ")
		return conn, ch, nil
	}

	return nil, nil, fmt.Errorf("failed to connect to RabbitMQ after %d retries: %v", retries, err)
}

func (w *EmailWorker) Start() error {
	// Connect to RabbitMQ with retries
	conn, ch, err := w.connectWithRetries(20, 10*time.Second)
	if err != nil {
		return fmt.Errorf("failed to start email worker: %v", err)
	}
	defer conn.Close()
	defer ch.Close()

	// Consume messages from the queue
	msgs, err := ch.Consume(
		w.queue, // queue
		"",      // consumer tag
		false,   // auto-ack (set to false for manual acknowledgment)
		false,   // exclusive
		false,   // no-local
		false,   // no-wait
		nil,     // args
	)
	if err != nil {
		return fmt.Errorf("failed to register a consumer: %v", err)
	}

	log.Printf("Email worker started, listening for messages on queue: %s", w.queue)

	// Process messages
	for msg := range msgs {
		var emailMsg EmailMessage
		if err := json.Unmarshal(msg.Body, &emailMsg); err != nil {
			log.Printf("Failed to unmarshal message: %v", err)
			msg.Nack(false, true) // Requeue the message on failure
			continue
		}

		// Send email
		m := gomail.NewMessage()
		m.SetHeader("From", w.smtpUsername)
		m.SetHeader("To", emailMsg.To)
		m.SetHeader("Subject", emailMsg.Subject)
		m.SetBody("text/plain", emailMsg.Body)

		d := gomail.NewDialer(w.smtpHost, w.smtpPort, w.smtpUsername, w.smtpPassword)
		if err := d.DialAndSend(m); err != nil {
			log.Printf("Failed to send email to %s: %v", emailMsg.To, err)
			msg.Nack(false, true) // Requeue the message on failure
			continue
		}

		log.Printf("Email sent to %s", emailMsg.To)
		msg.Ack(false) // Acknowledge the message on success
	}

	return nil
}

func main() {
	// Initialize logger with microseconds for precise timing
	log.SetFlags(log.LstdFlags | log.Lmicroseconds | log.Lshortfile)

	// Get environment variables
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPortStr := os.Getenv("SMTP_PORT")
	smtpUsername := os.Getenv("SMTP_USERNAME")
	smtpPassword := os.Getenv("SMTP_PASSWORD")
	rabbitmqHost := os.Getenv("RABBITMQ_HOST")
	rabbitmqPort := os.Getenv("RABBITMQ_PORT")

	// Validate environment variables
	if smtpHost == "" || smtpPortStr == "" || smtpUsername == "" || smtpPassword == "" ||
		rabbitmqHost == "" || rabbitmqPort == "" {
		log.Fatal("Missing required environment variables")
	}

	// Parse SMTP port
	smtpPort, err := strconv.Atoi(smtpPortStr)
	if err != nil {
		log.Fatalf("Invalid SMTP_PORT: %v", err)
	}

	// Construct RabbitMQ URL
	rabbitURL := fmt.Sprintf("amqp://%s:%s@%s:%s/", "guest", "guest", rabbitmqHost, rabbitmqPort)

	// Log connection attempt
	log.Printf("Starting email worker with RabbitMQ URL: amqp://%s:***@%s:%s/", "guest", rabbitmqHost, rabbitmqPort)

	// Initialize worker
	worker := NewEmailWorker(
		rabbitURL,
		"email_queue",
		smtpHost,
		smtpPort,
		smtpUsername,
		smtpPassword,
	)

	// Start worker
	if err := worker.Start(); err != nil {
		log.Fatalf("Email worker failed: %v", err)
	}
}
