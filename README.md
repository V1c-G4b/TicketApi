# TicketApi

**[Português](#português)** · **[English](#english)**

---

**DIAGRAM**

<img width="3048" height="2782" alt="image" src="https://github.com/user-attachments/assets/6e8f20c7-a150-4560-ad8d-a54fc86d4164" />

---

## Português

Sistema de venda de ingressos com processamento assíncrono. A API (.NET 8) recebe a compra, trava o assento no Redis e publica na fila; um worker em Go consome a fila e persiste a compra no Postgres.

### Arquitetura

```
Cliente → API (.NET 8) → Redis (lock do assento)
                       → RabbitMQ (ticket-purchase-queue)
                              ↓
                       Worker (Go) → Postgres
                              ↓ (falha permanente)
                       ticket-purchase-queue.dlq
```

- **API** — Clean Architecture (`Api` / `Application` / `Domain` / `Infrastructure`). Adquire um lock distribuído no Redis (TTL de 30s) para o assento e responde `202 Accepted`. Se o assento já estiver travado, retorna `409 Conflict`. Se a publicação na fila falhar, o lock é liberado imediatamente.
- **Worker Go** — consome a fila com ack manual e idempotência garantida pelo banco:
  - sucesso → `CONFIRMED` + ack
  - compra duplicada (PK) → ack (ignora)
  - assento já vendido (índice único) → grava `FAILED` + ack
  - erro transitório do Postgres → requeue com backoff de 2s
  - mensagem inválida ou erro permanente → DLQ
- **Migrations** — Flyway (`db-migrations/sql`), roda antes da API e do worker subirem.

### Como rodar

```bash
docker compose up --build
```

| Serviço | URL |
|---|---|
| API (Swagger) | http://localhost:8080/swagger |
| RabbitMQ Management | http://localhost:15672 (guest/guest) |
| Postgres | localhost:5432 (postgres/postgres, db `ticketdb`) |
| Redis | localhost:6379 |

### Endpoint

`POST /tickets/purchase`

```json
{
  "eventId": "11111111-1111-1111-1111-111111111111",
  "userId": "22222222-2222-2222-2222-222222222222",
  "seatId": "33333333-3333-3333-3333-333333333333"
}
```

Respostas: `202 Accepted` (compra em processamento), `400` (GUID vazio), `409` (assento já travado por outra compra).

### Testes

```bash
cd worker-go && go test ./...
```

### Variáveis de ambiente

**API**

| Nome | Padrão |
|---|---|
| `ConnectionStrings__Redis` | `localhost:6379` |
| `RabbitMQ__Host` | `localhost` |

**Worker**

| Nome | Padrão |
|---|---|
| `POSTGRES_DSN` | `postgres://postgres:postgres@localhost:5432/ticketdb?sslmode=disable` |
| `RABBITMQ_URL` | `amqp://guest:guest@localhost:5672/` |
| `QUEUE_NAME` | `ticket-purchase-queue` |

---

## English

Ticket sales system with asynchronous processing. The API (.NET 8) receives the purchase, locks the seat in Redis and publishes to the queue; a Go worker consumes the queue and persists the purchase to Postgres.

### Architecture

```
Client → API (.NET 8) → Redis (seat lock)
                      → RabbitMQ (ticket-purchase-queue)
                             ↓
                      Worker (Go) → Postgres
                             ↓ (permanent failure)
                      ticket-purchase-queue.dlq
```

- **API** — Clean Architecture (`Api` / `Application` / `Domain` / `Infrastructure`). Acquires a distributed lock in Redis (30s TTL) for the seat and responds `202 Accepted`. If the seat is already locked, returns `409 Conflict`. If publishing to the queue fails, the lock is released immediately.
- **Go worker** — consumes the queue with manual ack and database-enforced idempotency:
  - success → `CONFIRMED` + ack
  - duplicate purchase (PK) → ack (ignored)
  - seat already sold (unique index) → record `FAILED` + ack
  - transient Postgres error → requeue with 2s backoff
  - invalid message or permanent error → DLQ
- **Migrations** — Flyway (`db-migrations/sql`), runs before the API and worker start.

### Running

```bash
docker compose up --build
```

| Service | URL |
|---|---|
| API (Swagger) | http://localhost:8080/swagger |
| RabbitMQ Management | http://localhost:15672 (guest/guest) |
| Postgres | localhost:5432 (postgres/postgres, db `ticketdb`) |
| Redis | localhost:6379 |

### Endpoint

`POST /tickets/purchase`

```json
{
  "eventId": "11111111-1111-1111-1111-111111111111",
  "userId": "22222222-2222-2222-2222-222222222222",
  "seatId": "33333333-3333-3333-3333-333333333333"
}
```

Responses: `202 Accepted` (purchase being processed), `400` (empty GUID), `409` (seat already locked by another purchase).

### Tests

```bash
cd worker-go && go test ./...
```

### Environment variables

**API**

| Name | Default |
|---|---|
| `ConnectionStrings__Redis` | `localhost:6379` |
| `RabbitMQ__Host` | `localhost` |

**Worker**

| Name | Default |
|---|---|
| `POSTGRES_DSN` | `postgres://postgres:postgres@localhost:5432/ticketdb?sslmode=disable` |
| `RABBITMQ_URL` | `amqp://guest:guest@localhost:5672/` |
| `QUEUE_NAME` | `ticket-purchase-queue` |
