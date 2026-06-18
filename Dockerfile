FROM golang:1.26-bookworm AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux \
  go build \
  -ldflags="-s -w" \
  -o server \
  ./cmd/server

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /app/server .
COPY --from=builder /go/bin/goose /usr/local/bin/goose
COPY db/migrations ./db/migrations
EXPOSE 3000
CMD goose \
    -dir ./db/migrations \
    postgres \
    "$DATABASE_URL" \
    up \
    && ./server

