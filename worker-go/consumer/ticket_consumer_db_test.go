package consumer

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func newTestConsumer(t *testing.T) *TicketConsumer {
	t.Helper()

	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_DSN não definido; pulando teste de integração")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("não consegui abrir o pool de teste: %v", err)
	}
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(context.Background(), "TRUNCATE ticket_purchases"); err != nil {
		t.Fatalf("não consegui limpar ticket_purchases: %v", err)
	}

	return NewTicketConsumer(nil, pool)
}

func novaCompra(eventID, seatID string) TicketOrder {
	return TicketOrder{
		PurchaseID:  uuid.NewString(),
		EventID:     eventID,
		UserID:      uuid.NewString(),
		SeatID:      seatID,
		RequestedAt: time.Now().UTC().Truncate(time.Microsecond),
	}
}

func statusDaCompra(t *testing.T, tc *TicketConsumer, purchaseID string) string {
	t.Helper()

	var status string
	err := tc.dbPool.QueryRow(context.Background(),
		"SELECT status FROM ticket_purchases WHERE id = $1", purchaseID,
	).Scan(&status)
	if err != nil {
		t.Fatalf("compra %s não encontrada no banco: %v", purchaseID, err)
	}
	return status
}

func TestSavePurchaseConfirmaCompraNova(t *testing.T) {
	tc := newTestConsumer(t)

	compra := novaCompra("ev-1", "assento-1")
	if err := tc.savePurchase(compra); err != nil {
		t.Fatalf("compra nova deveria ser aceita, veio: %v", err)
	}

	if got := statusDaCompra(t, tc, compra.PurchaseID); got != "CONFIRMED" {
		t.Errorf("status = %q, esperado CONFIRMED", got)
	}
}

func TestSavePurchaseDetectaCompraDuplicada(t *testing.T) {
	tc := newTestConsumer(t)

	compra := novaCompra("ev-1", "assento-1")
	if err := tc.savePurchase(compra); err != nil {
		t.Fatalf("primeira gravação falhou: %v", err)
	}

	err := tc.savePurchase(compra)
	if !errors.Is(err, ErrAlreadyProcessed) {
		t.Errorf("redelivery da mesma compra: err = %v, esperado ErrAlreadyProcessed", err)
	}
}

func TestSavePurchaseDetectaAssentoVendido(t *testing.T) {
	tc := newTestConsumer(t)

	primeira := novaCompra("ev-1", "assento-1")
	if err := tc.savePurchase(primeira); err != nil {
		t.Fatalf("primeira compra falhou: %v", err)
	}

	concorrente := novaCompra("ev-1", "assento-1")
	err := tc.savePurchase(concorrente)
	if !errors.Is(err, ErrSeatTaken) {
		t.Errorf("segunda compra do mesmo assento: err = %v, esperado ErrSeatTaken", err)
	}
}

func TestRecordRejectedGravaLinhaFailed(t *testing.T) {
	tc := newTestConsumer(t)

	primeira := novaCompra("ev-1", "assento-1")
	if err := tc.savePurchase(primeira); err != nil {
		t.Fatalf("primeira compra falhou: %v", err)
	}

	rejeitada := novaCompra("ev-1", "assento-1")
	if err := tc.savePurchase(rejeitada); !errors.Is(err, ErrSeatTaken) {
		t.Fatalf("esperava ErrSeatTaken, veio: %v", err)
	}

	if err := tc.recordRejected(rejeitada); err != nil {
		t.Fatalf("recordRejected falhou: %v", err)
	}

	if got := statusDaCompra(t, tc, rejeitada.PurchaseID); got != "FAILED" {
		t.Errorf("status da compra rejeitada = %q, esperado FAILED", got)
	}

	if got := statusDaCompra(t, tc, primeira.PurchaseID); got != "CONFIRMED" {
		t.Errorf("compra vencedora foi afetada: status = %q, esperado CONFIRMED", got)
	}
}

func TestRecordRejectedEhIdempotente(t *testing.T) {
	tc := newTestConsumer(t)

	primeira := novaCompra("ev-1", "assento-1")
	if err := tc.savePurchase(primeira); err != nil {
		t.Fatalf("primeira compra falhou: %v", err)
	}

	rejeitada := novaCompra("ev-1", "assento-1")
	if err := tc.recordRejected(rejeitada); err != nil {
		t.Fatalf("primeiro recordRejected falhou: %v", err)
	}
	if err := tc.recordRejected(rejeitada); err != nil {
		t.Fatalf("recordRejected repetido deveria ser idempotente, veio: %v", err)
	}

	if err := tc.savePurchase(rejeitada); !errors.Is(err, ErrAlreadyProcessed) {
		t.Errorf("redelivery após rejeição: err = %v, esperado ErrAlreadyProcessed", err)
	}
}
