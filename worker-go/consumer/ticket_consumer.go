package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"worker-go/metrics"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
)

type TicketOrder struct {
	PurchaseID  string    `json:"PurchaseId"`
	EventID     string    `json:"EventId"`
	UserID      string    `json:"UserId"`
	SeatID      string    `json:"SeatId"`
	RequestedAt time.Time `json:"RequestedAt"`
}

const (
	constraintPurchaseID = "ticket_purchases_pkey"
	constraintSeatActive = "uq_ticket_event_seat_active"

	statusConfirmed = "CONFIRMED"
	statusFailed    = "FAILED"

	sqlStateUniqueViolation = "23505"

	deadLetterExchange    = "ticket-purchase-dlx"
	deadLetterRoutingKey  = "ticket-purchase-dead"
	deadLetterQueueSuffix = ".dlq"

	requeueBackoff = 2 * time.Second
)

var (
	ErrAlreadyProcessed = errors.New("compra já processada")
	ErrSeatTaken        = errors.New("assento já vendido")
)

func decodeTicketOrder(body []byte) (TicketOrder, bool) {
	var order TicketOrder
	if err := json.Unmarshal(body, &order); err != nil {
		return TicketOrder{}, false
	}
	return order, order.PurchaseID != ""
}

type TicketConsumer struct {
	conn   *amqp.Connection
	dbPool *pgxpool.Pool
}

func (tc *TicketConsumer) savePurchase(intent TicketOrder) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
       INSERT INTO ticket_purchases (id, event_id, user_id, seat_id, status, created_at)
       VALUES ($1, $2, $3, $4, $5, $6)
    `

	_, err := tc.dbPool.Exec(ctx, query,
		intent.PurchaseID, intent.EventID, intent.UserID,
		intent.SeatID, statusConfirmed, intent.RequestedAt,
	)
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == sqlStateUniqueViolation {
		switch pgErr.ConstraintName {
		case constraintPurchaseID:
			return ErrAlreadyProcessed
		case constraintSeatActive:
			return ErrSeatTaken
		}
	}

	return fmt.Errorf("insert ticket_purchases: %w", err)
}

func (tc *TicketConsumer) recordRejected(intent TicketOrder) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		INSERT INTO ticket_purchases (id, event_id, user_id, seat_id, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO NOTHING
	`

	_, err := tc.dbPool.Exec(ctx, query,
		intent.PurchaseID, intent.EventID, intent.UserID,
		intent.SeatID, statusFailed, intent.RequestedAt,
	)
	if err != nil {
		return fmt.Errorf("insert compra rejeitada: %w", err)
	}
	return nil
}

func isTransient(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return true
	}
	if len(pgErr.Code) < 2 {
		return false
	}
	switch pgErr.Code[:2] {
	case "08", "53", "57", "58":
		return true
	}
	return false
}

func wait(ctx context.Context, d time.Duration) {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

func NewTicketConsumer(conn *amqp.Connection, dbPool *pgxpool.Pool) *TicketConsumer {
	return &TicketConsumer{
		conn:   conn,
		dbPool: dbPool,
	}
}

func declareTopology(ch *amqp.Channel, queueName string) (amqp.Queue, error) {
	deadLetterQueue := queueName + deadLetterQueueSuffix

	if err := ch.ExchangeDeclare(deadLetterExchange, "direct", true, false, false, false, nil); err != nil {
		return amqp.Queue{}, fmt.Errorf("declarar exchange '%s': %w", deadLetterExchange, err)
	}

	if _, err := ch.QueueDeclare(deadLetterQueue, true, false, false, false, nil); err != nil {
		return amqp.Queue{}, fmt.Errorf("declarar DLQ '%s': %w", deadLetterQueue, err)
	}

	if err := ch.QueueBind(deadLetterQueue, deadLetterRoutingKey, deadLetterExchange, false, nil); err != nil {
		return amqp.Queue{}, fmt.Errorf("vincular DLQ '%s' ao exchange '%s': %w", deadLetterQueue, deadLetterExchange, err)
	}

	q, err := ch.QueueDeclare(queueName, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange":    deadLetterExchange,
		"x-dead-letter-routing-key": deadLetterRoutingKey,
	})
	if err != nil {
		return amqp.Queue{}, fmt.Errorf("declarar fila '%s': %w", queueName, err)
	}

	return q, nil
}

func (tc *TicketConsumer) handleDelivery(ctx context.Context, d amqp.Delivery) {
	start := time.Now()

	intent, ok := decodeTicketOrder(d.Body)
	if !ok {
		log.Printf("mensagem inválida, enviando para a DLQ: %s", string(d.Body))
		nack(d, false)
		metrics.ObserveOutcome(metrics.OutcomeInvalidPayload, start)
		return
	}

	switch err := tc.savePurchase(intent); {
	case err == nil:
		log.Printf("compra confirmada: %s", intent.PurchaseID)
		ack(d)
		metrics.ObserveOutcome(metrics.OutcomeConfirmed, start)

	case errors.Is(err, ErrAlreadyProcessed):
		log.Printf("compra %s já processada, ignorando", intent.PurchaseID)
		ack(d)
		metrics.ObserveOutcome(metrics.OutcomeDuplicate, start)

	case errors.Is(err, ErrSeatTaken):
		if rejErr := tc.recordRejected(intent); rejErr != nil {
			log.Printf("não consegui registrar a rejeição de %s, devolvendo para a fila: %v", intent.PurchaseID, rejErr)
			wait(ctx, requeueBackoff)
			nack(d, true)
			metrics.ObserveOutcome(metrics.OutcomeRequeued, start)
			return
		}
		log.Printf("assento %s já vendido, compra %s registrada como %s", intent.SeatID, intent.PurchaseID, statusFailed)
		ack(d)
		metrics.ObserveOutcome(metrics.OutcomeSeatTaken, start)

	case isTransient(err):
		log.Printf("erro transitório em %s, devolvendo para a fila: %v", intent.PurchaseID, err)
		wait(ctx, requeueBackoff)
		nack(d, true)
		metrics.ObserveOutcome(metrics.OutcomeRequeued, start)

	default:
		log.Printf("erro permanente em %s, enviando para a DLQ: %v", intent.PurchaseID, err)
		nack(d, false)
		metrics.ObserveOutcome(metrics.OutcomeDeadLettered, start)
	}
}

func (tc *TicketConsumer) StartListening(ctx context.Context, queueName string) error {
	ch, err := tc.conn.Channel()
	if err != nil {
		return fmt.Errorf("falha ao abrir canal RabbitMQ: %w", err)
	}
	defer ch.Close()

	q, err := declareTopology(ch, queueName)
	if err != nil {
		return err
	}

	msgs, err := ch.ConsumeWithContext(ctx, q.Name, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("falha ao registrar consumidor RabbitMQ: %w", err)
	}

	log.Printf("[*] Aguardando mensagens na fila '%s'. Para sair pressione CTRL+C", q.Name)

	for {
		select {
		case <-ctx.Done():
			log.Println("Encerrando consumo de mensagens...")
			return nil
		case d, ok := <-msgs:
			if !ok {
				log.Println("Canal de mensagens fechado.")
				return nil
			}
			tc.handleDelivery(ctx, d)
		}
	}
}

func ack(d amqp.Delivery) {
	if err := d.Ack(false); err != nil {
		log.Printf("erro ao dar ack na mensagem: %v", err)
	}
}

func nack(d amqp.Delivery, requeue bool) {
	if err := d.Nack(false, requeue); err != nil {
		log.Printf("erro ao dar nack na mensagem: %v", err)
	}
}
