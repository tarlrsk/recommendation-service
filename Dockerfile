FROM golang:1.25-alpine AS builder

# Set working directory
WORKDIR /app

# Copy dependency files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
# CGO_ENABLED=0 creates a static binary that works on lightweight Alpine
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

FROM alpine:latest

# Install security certs and redis-cli for healthchecks if needed
RUN apk --no-cache add ca-certificates redis

WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /app/main .

# Expose the API port
EXPOSE 8080

# Default command to run the API
CMD ["./main"]