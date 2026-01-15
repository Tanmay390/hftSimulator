# Stage 1: Build the application
FROM golang:1.25-bookworm as builder
WORKDIR /app

# Install build deps
RUN apt-get update && apt-get install -y gcc g++ librdkafka-dev pkg-config && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .

# Build with CGO enabled
RUN CGO_ENABLED=1 GOOS=linux go build -mod=vendor -o /app/server ./services/order-gateway/cmd/main.go

# Stage 2: Final image (small)
FROM debian:bookworm-slim

WORKDIR /app
RUN apt-get update && apt-get install -y librdkafka1 && rm -rf /var/lib/apt/lists/*

COPY --from=builder /app/server .

CMD ["./server"]
