# Stage 1: Build the application
FROM golang:1.25-bookworm as builder
WORKDIR /app

# Install build dependencies for the C-based Kafka library
RUN apt-get update && apt-get install -y gcc g++ librdkafka-dev pkg-config && rm -rf /var/lib/apt/lists/*

# Copy module and vendor files
COPY go.mod go.sum ./
COPY vendor ./vendor

# Copy all source code
COPY . .

# Build with CGO enabled for librdkafka, using the vendored modules
RUN CGO_ENABLED=1 GOOS=linux go build -mod=vendor -o /app/server ./services/clearing-settlement/cmd/main.go

# Stage 2: Create the final, small production image
FROM debian:bookworm-slim

WORKDIR /app

# Install only the runtime dependency for librdkafka
RUN apt-get update && apt-get install -y librdkafka1 && rm -rf /var/lib/apt/lists/*

# Copy the compiled binary from the builder stage
COPY --from=builder /app/server .

# Set the command to run the application
CMD ["./server"]