# Multi-stage build for JLPT API
# Builder stage
FROM golang:1.26.1-alpine AS builder

# Install git and ca-certificates for fetching dependencies
RUN apk add --no-cache git ca-certificates

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build static binary
# CGO_ENABLED=0: Disable CGO for static linking
# -w: Omit DWARF symbol table (reduces size)
# -s: Omit symbol table and debug info (reduces size)
# -extldflags "-static": Force static linking
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -extldflags '-static'" \
    -a -installsuffix cgo \
    -o /app/jlpt-api \
    ./cmd/api/main.go

# Create audio storage directory in builder stage (to copy to distroless)
RUN mkdir -p /tmp/jlpt-audio && chmod 777 /tmp/jlpt-audio

# Runner stage - Distroless static
# Using nonroot variant for better security (runs as non-root user)
FROM gcr.io/distroless/static:nonroot

# Copy the static binary from builder
COPY --from=builder /app/jlpt-api /jlpt-api

# Copy CA certificates for HTTPS requests to LLM APIs
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy audio storage directory with correct permissions
COPY --from=builder --chown=nonroot:nonroot /tmp/jlpt-audio /tmp/jlpt-audio

# Expose the application port
EXPOSE 8080

# Set environment defaults
ENV PORT=8080 \
    LOG_LEVEL=info \
    AUDIO_STORAGE_DIR=/tmp/jlpt-audio

# Run as non-root user
USER nonroot:nonroot

# Run the binary
ENTRYPOINT ["/jlpt-api"]
