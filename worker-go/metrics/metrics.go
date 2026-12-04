package metrics

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	OutcomeConfirmed      = "confirmed"
	OutcomeDuplicate      = "duplicate"
	OutcomeSeatTaken      = "seat_taken"
	OutcomeInvalidPayload = "invalid_payload"
	OutcomeRequeued       = "requeued"
	OutcomeDeadLettered   = "dead_lettered"
)

var (
	MessagesProcessed = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ticket_worker_messages_processed_total",
		Help: "Mensagens consumidas da fila, por desfecho do processamento.",
	}, []string{"outcome"})

	ProcessingDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "ticket_worker_processing_duration_seconds",
		Help:    "Tempo para processar uma mensagem, do consumo até o ack/nack.",
		Buckets: prometheus.DefBuckets,
	})
)

func ObserveOutcome(outcome string, start time.Time) {
	MessagesProcessed.WithLabelValues(outcome).Inc()
	ProcessingDuration.Observe(time.Since(start).Seconds())
}

func Serve(ctx context.Context, addr string) error {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("erro ao encerrar o servidor de métricas: %v", err)
		}
	}()

	log.Printf("[*] Métricas disponíveis em %s/metrics", addr)

	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
