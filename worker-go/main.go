package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"worker-go/consumer"
	"worker-go/database"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("Worker encerrado com erro: %v", err)
	}
	log.Println("Worker encerrado com sucesso.")
}

// run mantém os defers vivos: log.Fatalf no main() pularia o fechamento do
// pool e da conexão.
func run() error {
	postgresDSN := getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/ticketdb?sslmode=disable")
	rabbitMQURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	// Fila onde o ticket_api de fato publica (singular, sem "s" em purchase).
	queueName := getEnv("QUEUE_NAME", "ticket-purchase-queue")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbPool, err := database.NewPostgresPool(postgresDSN)
	if err != nil {
		return fmt.Errorf("falha crítica no banco de dados: %w", err)
	}
	defer dbPool.Close()

	rabbitConn, err := amqp.Dial(rabbitMQURL)
	if err != nil {
		return fmt.Errorf("falha crítica ao conectar no RabbitMQ: %w", err)
	}
	defer rabbitConn.Close()

	ticketConsumer := consumer.NewTicketConsumer(rabbitConn, dbPool)

	return ticketConsumer.StartListening(ctx, queueName)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
