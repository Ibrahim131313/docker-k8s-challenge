
# Stage 1: Build
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy dependency files first
COPY app/go.mod app/go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY app/ ./

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -o myapp ./main.go


# Stage 2: Runtime
FROM alpine:3.21

WORKDIR /app

# Install CA certificates
RUN apk add --no-cache ca-certificates

# Copy only the compiled binary
COPY --from=builder /app/myapp .

# Run as non-root user
RUN adduser -D -H appuser
USER appuser

EXPOSE 80

CMD ["./myapp"]
