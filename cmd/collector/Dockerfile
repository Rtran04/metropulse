#Build stage
FROM golang:1.25-alpine AS builder

# Install build dependencies for SQLite
RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
Run go mod download

# Copy source code
COPY . .

#vuild the collector binary
RUN CGO_ENABLED=1 go build -o collector ./cmd/collector

# Runtime stage
FROM alpine:latest

WORKDIR /app

# Install runtime dependencies
RUN apk --no-cache add ca-certificates sqlite-libs

# Install CA certificates for HTTPS
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/collector .

# create data directory
Run mkdir -p /app/data

# Expose ports
EXPOSE 080 50051

# Run collector
CMD ["./collector"]