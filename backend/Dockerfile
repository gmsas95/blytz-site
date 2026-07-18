# =============================================================================
# BLYTZ.SITE BACKEND - Multi-stage Dockerfile
# =============================================================================
# Build stage
FROM golang:1.22-alpine AS builder

# Install git and ca-certificates for building
RUN apk add --no-cache git ca-certificates

# Set working directory
WORKDIR /app

# Copy go mod files first (for better caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the API binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o blytz-api ./cmd/api

# =============================================================================
# Production stage
# =============================================================================
FROM alpine:latest

# Install ca-certificates for HTTPS requests to Cloudflare/Stripe
RUN apk --no-cache add ca-certificates wget

# Create non-root user
RUN addgroup -g 1000 -S blytz && \
    adduser -u 1000 -S blytz -G blytz

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/blytz-api .

# Change ownership to non-root user
RUN chown -R blytz:blytz /app

# Switch to non-root user
USER blytz

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=60s --retries=5 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/healthz || exit 1

# Run the API
CMD ["./blytz-api"]
