package consumer

import (
	"testing"
	"time"
)

// Payload capturado da fila ticket-purchase-queue em 2026-08-12, publicado
// pelo ticket_api. Serve de contrato: se o produtor mudar o formato, o teste
// quebra antes do worker engolir a mensagem em silêncio.
const realTicketPayload = `{"PurchaseId":"89adfb9b-f0d5-4c4f-b450-4e2f91b06a6e","EventId":"3fa85f64-5717-4562-b3fc-2c963f66afa6","UserId":"3fa85f64-5717-4562-b3fc-2c963f66afa6","SeatId":"3fa85f64-5717-4562-b3fc-2c963f66afa6","RequestedAt":"2026-08-12T12:45:58.0940674Z"}`

func TestDecodeTicketOrderPayloadReal(t *testing.T) {
	order, ok := decodeTicketOrder([]byte(realTicketPayload))
	if !ok {
		t.Fatalf("payload real do produtor não foi reconhecido como TicketOrder")
	}

	if order.PurchaseID != "89adfb9b-f0d5-4c4f-b450-4e2f91b06a6e" {
		t.Errorf("PurchaseID = %q, esperado %q", order.PurchaseID, "89adfb9b-f0d5-4c4f-b450-4e2f91b06a6e")
	}
	if order.EventID != "3fa85f64-5717-4562-b3fc-2c963f66afa6" {
		t.Errorf("EventID = %q, esperado preenchido", order.EventID)
	}
	if order.UserID != "3fa85f64-5717-4562-b3fc-2c963f66afa6" {
		t.Errorf("UserID = %q, esperado preenchido", order.UserID)
	}
	if order.SeatID != "3fa85f64-5717-4562-b3fc-2c963f66afa6" {
		t.Errorf("SeatID = %q, esperado preenchido", order.SeatID)
	}

	want := time.Date(2026, 8, 12, 12, 45, 58, 94067400, time.UTC)
	if !order.RequestedAt.Equal(want) {
		t.Errorf("RequestedAt = %v, esperado %v", order.RequestedAt, want)
	}
}

func TestDecodeTicketOrderRejeitaNaoTicket(t *testing.T) {
	casos := []struct {
		nome string
		body string
	}{
		{"pedido de café", `{"coffee_type":"latte","price":4.5}`},
		{"json vazio", `{}`},
		{"json inválido", `não sou json`},
		{"campos presentes mas vazios", `{"PurchaseId":"","EventId":""}`},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if _, ok := decodeTicketOrder([]byte(c.body)); ok {
				t.Errorf("decodeTicketOrder aceitou %q como pedido de ticket", c.body)
			}
		})
	}
}

func TestDecodeCoffeeOrder(t *testing.T) {
	order, ok := decodeCoffeeOrder([]byte(`{"coffee_type":"latte","price":4.5}`))
	if !ok {
		t.Fatalf("pedido de café válido não foi reconhecido")
	}
	if order.CoffeeType != "latte" || order.Price != 4.5 {
		t.Errorf("decodificado = %+v, esperado latte/4.5", order)
	}

	if _, ok := decodeCoffeeOrder([]byte(realTicketPayload)); ok {
		t.Errorf("payload de ticket foi aceito como pedido de café")
	}
}
