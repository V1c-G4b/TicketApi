package consumer

import (
	"context"
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestIsTransient(t *testing.T) {
	casos := []struct {
		nome string
		err  error
		want bool
	}{
		{"conexão recusada", &net.OpError{Op: "dial", Err: errors.New("connection refused")}, true},
		{"timeout do nosso context", context.DeadlineExceeded, true},
		{"servidor fora do ar (08006)", &pgconn.PgError{Code: "08006"}, true},
		{"sem conexões livres (53300)", &pgconn.PgError{Code: "53300"}, true},
		{"admin derrubou a sessão (57P01)", &pgconn.PgError{Code: "57P01"}, true},
		{"uuid malformado (22P02)", &pgconn.PgError{Code: "22P02"}, false},
		{"coluna nula (23502)", &pgconn.PgError{Code: "23502"}, false},
		{"tabela não existe (42P01)", &pgconn.PgError{Code: "42P01"}, false},
		{"erro de pg embrulhado", fmt.Errorf("insert: %w", &pgconn.PgError{Code: "22P02"}), false},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := isTransient(c.err); got != c.want {
				t.Errorf("isTransient(%v) = %v, esperado %v", c.err, got, c.want)
			}
		})
	}
}
