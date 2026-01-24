# Build stage
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /litegate \
    ./cmd/server

# Runtime stage
FROM alpine:3.20

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user for security
RUN addgroup -g 1000 litegate && \
    adduser -u 1000 -G litegate -s /bin/sh -D litegate

WORKDIR /app

# Copy binary from builder
COPY --from=builder /litegate /app/litegate

# Copy migrations for runtime migration support
COPY migrations /app/migrations

# Set ownership
RUN chown -R litegate:litegate /app

# Switch to non-root user
USER litegate

# Expose the application port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -q --spider http://localhost:8080/health/live || exit 1

# Set entrypoint
ENTRYPOINT ["/app/litegate"]
