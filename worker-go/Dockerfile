# syntax=docker/dockerfile:1

# ---------- build ----------
FROM golang:1.26-alpine AS build
WORKDIR /src

# Camada separada de deps: só refaz o download quando go.mod/go.sum mudam.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

# CGO_ENABLED=0 -> binário estático, roda em qualquer base sem libc.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/worker .

# ---------- runtime ----------
FROM alpine:3.22 AS final

# ca-certificates: TLS caso o DSN do Postgres ou a URL do RabbitMQ usem sslmode/amqps.
RUN apk add --no-cache ca-certificates tzdata

COPY --from=build /out/worker /usr/local/bin/worker

USER nobody

# Serve apenas /metrics e /healthz; o trabalho real vem da fila.
EXPOSE 2112

ENTRYPOINT ["/usr/local/bin/worker"]
