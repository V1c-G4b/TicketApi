package consumer

import (
	"context"
	"testing"

	"worker-go/metrics"

	"github.com/prometheus/client_golang/prometheus/testutil"
	amqp "github.com/rabbitmq/amqp091-go"
)

type fakeAcker struct {
	acked    bool
	nacked   bool
	requeued bool
}

func (f *fakeAcker) Ack(uint64, bool) error { f.acked = true; return nil }

func (f *fakeAcker) Nack(_ uint64, _ bool, requeue bool) error {
	f.nacked = true
	f.requeued = requeue
	return nil
}

func (f *fakeAcker) Reject(_ uint64, requeue bool) error {
	f.nacked = true
	f.requeued = requeue
	return nil
}

func deliveryComCorpo(body string) (amqp.Delivery, *fakeAcker) {
	acker := &fakeAcker{}
	return amqp.Delivery{Acknowledger: acker, Body: []byte(body)}, acker
}

func TestHandleDeliveryContaPayloadInvalido(t *testing.T) {
	antes := testutil.ToFloat64(metrics.MessagesProcessed.WithLabelValues(metrics.OutcomeInvalidPayload))

	d, acker := deliveryComCorpo(`{"coffee_type":"latte"}`)

	tc := NewTicketConsumer(nil, nil)
	tc.handleDelivery(context.Background(), d)

	depois := testutil.ToFloat64(metrics.MessagesProcessed.WithLabelValues(metrics.OutcomeInvalidPayload))
	if depois != antes+1 {
		t.Errorf("counter de %s = %v, esperado %v", metrics.OutcomeInvalidPayload, depois, antes+1)
	}

	if !acker.nacked {
		t.Error("payload inválido deveria receber nack")
	}
	if acker.requeued {
		t.Error("payload inválido não deve voltar para a fila; vai para a DLQ")
	}
}
