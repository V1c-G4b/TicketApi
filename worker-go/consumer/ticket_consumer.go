package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"

	rabbitmq "worker-go/infra"
)

type CoffeeOrder struct {
	CoffeeType string  `json:"coffee_type"`
	Price      float64 `json:"price"`
}

type TicketOrder struct {
	PurchaseID  string    `json:"PurchaseId"`
	EventID     string    `json:"EventId"`
	UserID      string    `json:"UserId"`
	SeatID      string    `json:"SeatId"`
	RequestedAt time.Time `json:"RequestedAt"`
}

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
		intent.PurchaseID,
		intent.EventID,
		intent.UserID,
		intent.SeatID,
		"CONFIRMED",
		intent.RequestedAt,
	)

	return err
}

func NewTicketConsumer(conn *amqp.Connection, dbPool *pgxpool.Pool) *TicketConsumer {
	return &TicketConsumer{
		conn:   conn,
		dbPool: dbPool,
	}
}

func (tc *TicketConsumer) StartListening(ctx context.Context, queueName string) error {
	var msgs <-chan amqp.Delivery
	var err error

	if tc != nil && tc.conn != nil {
		ch, err := tc.conn.Channel()
		if err != nil {
			return fmt.Errorf("falha ao abrir canal RabbitMQ: %w", err)
		}
		defer ch.Close()

		q, err := ch.QueueDeclarePassive(
			queueName,
			true,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			return fmt.Errorf("fila '%s' indisponível (ela existe no broker?): %w", queueName, err)
		}

		msgs, err = ch.ConsumeWithContext(
			ctx,
			q.Name,
			"",
			true,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			return fmt.Errorf("falha ao registrar consumidor RabbitMQ: %w", err)
		}
	} else {
		if rabbitmq.RabbitMQClient == nil {
			rabbitmq.NewRabbitMQConnection()
		}
		msgs, err = rabbitmq.RabbitMQClient.ConsumeRabbitMQQueue(queueName)
		if err != nil {
			return fmt.Errorf("falha ao consumir fila RabbitMQ via infra: %w", err)
		}
	}

	log.Printf("[*] Aguardando mensagens na fila '%s'. Para sair pressione CTRL+C", queueName)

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

			if ticketOrder, ok := decodeTicketOrder(d.Body); ok {

				err = tc.savePurchase(ticketOrder)
				if err != nil {
					log.Printf("Erro ao gravar no Postgres: %v. Devolvendo para a fila...\n", err)
					continue
				}

				fmt.Printf("Pedido de ticket recebido: PurchaseID = %s, EventID = %s, UserID = %s, SeatID = %s, RequestedAt = %s\n",
					ticketOrder.PurchaseID, ticketOrder.EventID, ticketOrder.UserID,
					ticketOrder.SeatID, ticketOrder.RequestedAt.Format(time.RFC3339))
				continue
			}

			fmt.Printf("Mensagem recebida: %s\n", string(d.Body))
		}
	}
}
