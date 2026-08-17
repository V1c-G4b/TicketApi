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
	"worker-go/metrics"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("Worker encerrado com erro: %v", err)
	}
	log.Println("Worker encerrado com sucesso.")
}


func run() error {
	postgresDSN := getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/ticketdb?sslmode=disable")
	rabbitMQURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	queueName := getEnv("QUEUE_NAME", "ticket-purchase-queue")
	metricsAddr := getEnv("METRICS_ADDR", ":2112")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := metrics.Serve(ctx, metricsAddr); err != nil {
			log.Printf("servidor de métricas encerrado com erro: %v", err)
		}
	}()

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
