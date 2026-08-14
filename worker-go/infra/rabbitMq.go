package rabbitmq

import (
	"log"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
)

var RabbitMQClient *RabbitMQ

type RabbitMQ struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
}

func NewRabbitMQConnection() {
	url := os.Getenv("RABBITMQ_CONNECTION_URL")
	if url == "" {
		url = os.Getenv("RABBITMQ_URL")
	}
	if url == "" {
		url = "amqp://guest:guest@localhost:5672/"
	}

	conn, err := amqp.Dial(url)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %s", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a RabbitMQ channel: %s", err)
	}

	RabbitMQClient = &RabbitMQ{
		Conn:    conn,
		Channel: ch,
	}
}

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

func (r *RabbitMQ) ConsumeRabbitMQQueue(queueName string) (<-chan amqp.Delivery, error) {
	_, err := r.Channel.QueueDeclare(
		queueName, 
		true,      
		false,     
		false,     
		false,     
		nil,       
	)
	if err != nil {
		return nil, err
	}

	msgs, err := r.Channel.Consume(
		queueName, 
		"",        
		true,      
		false,     
		false,     
		false,     
		nil,       
	)
	if err != nil {
		return nil, err
	}

	return msgs, nil
}

