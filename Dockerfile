
# Stage 1: Build
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy Go dependencies
COPY app/go.mod ./

# Download dependencies
RUN go mod download

# Copy application source code
COPY app/ ./

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o myapp ./main.go


# Stage 2: Runtime
FROM alpine:3.21

WORKDIR /app

# Install CA certificates
RUN apk add --no-cache ca-certificates

# Create non-root user
RUN adduser -D -H appuser

# Copy compiled binary
COPY --from=builder --chown=appuser:appuser /app/myapp .

# Run as non-root user
USER appuser

EXPOSE 80

CMD ["./myapp"]
