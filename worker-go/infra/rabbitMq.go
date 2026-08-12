package rabbitmq

import (
	"log"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
)

var RabbitMQClient *RabbitMQ

// STRUCT TO STORE RABBITMQ CONNECTION AND CHANNEL
type RabbitMQ struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
}

// FUNCTION TO CREATE A NEW RABBITMQ CONNECTION AND CHANNEL
func NewRabbitMQConnection() {
	url := os.Getenv("RABBITMQ_CONNECTION_URL")
	if url == "" {
		url = os.Getenv("RABBITMQ_URL")
	}
	if url == "" {
		url = "amqp://guest:guest@localhost:5672/"
	}

	// CONNECT TO RABBITMQ
	conn, err := amqp.Dial(url)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %s", err)
	}

	// OPEN A RABBITMQ CHANNEL
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a RabbitMQ channel: %s", err)
	}

	// STORE RABBITMQ CONNECTION AND CHANNEL
	RabbitMQClient = &RabbitMQ{
		Conn:    conn,
		Channel: ch,
	}
}

// CloseConnection closes the RabbitMQ channel and connection safely.
func (r *RabbitMQ) CloseConnection() {
	if r != nil {
		if r.Channel != nil {
			r.Channel.Close()
		}
		if r.Conn != nil {
			r.Conn.Close()
		}
	}
}

// ConsumeRabbitMQQueue declares and starts consuming messages from the specified queue.
func (r *RabbitMQ) ConsumeRabbitMQQueue(queueName string) (<-chan amqp.Delivery, error) {
	_, err := r.Channel.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		return nil, err
	}

	msgs, err := r.Channel.Consume(
		queueName, // queue
		"",        // consumer
		true,      // auto-ack
		false,     // exclusive
		false,     // no-local
		false,     // no-wait
		nil,       // args
	)
	if err != nil {
		return nil, err
	}

	return msgs, nil
}

