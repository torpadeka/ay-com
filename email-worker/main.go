// email-worker/main.go
package main

import (
	"encoding/json"
	"log"
	"os"
	"strconv"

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

func (w *EmailWorker) Start() error {
	// Connect to RabbitMQ
	conn, err := amqp091.Dial(w.rabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}
	defer ch.Close()

	// Declare the queue
	q, err := ch.QueueDeclare(
		w.queue, // queue name
		true,    // durable
		false,   // auto-delete
		false,   // exclusive
		false,   // no-wait
		nil,     // args
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	// Consume messages from the queue
	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer tag
		false,  // auto-ack (set to false for manual acknowledgment)
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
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
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort, portErr := strconv.Atoi(os.Getenv("SMTP_PORT"))
	smtpUsername := os.Getenv("SMTP_USERNAME")
	smtpPassword := os.Getenv("SMTP_PASSWORD")

	worker := NewEmailWorker(
		"amqp://guest:guest@localhost:5672/", // RabbitMQ URL
		"email_queue",                        // Queue name (must match what api-gateway publishes to)
		smtpHost,
		smtpPort,
		smtpUsername,
		smtpPassword,
	)

	if err := worker.Start(); err != nil {
		log.Fatalf("Email worker failed: %v", err)
	}

	if portErr != nil {
		log.Fatalf("Email worker failed: %v", portErr)
	}
}
