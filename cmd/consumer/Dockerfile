# Build stage
FROM golang:1.25-alpine AS builder

# Install build dependencies for SQLite
RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the consumer binary
RUN CGO_ENABLED=1 go build -o consumer ./cmd/consumer

# Runtime stage
FROM alpine:latest

WORKDIR /app

# Install runtime dependencies
RUN apk --no-cache add ca-certificates sqlite-libs

# Install CA certificates 
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/consumer .

# Create data directory
RUN mkdir -p /app/data

# Run the consumer 
CMD ["./consumer"]