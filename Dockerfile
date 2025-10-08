# Stage 1: Build the Go application
FROM golang:1.24-alpine AS builder

# Environment
ENV GO111MODULE=on \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

# Working directory
WORKDIR /app

# Copy source code
COPY . .

# Download dependencies
RUN go mod download

# Build the binary
RUN go build -o vehicle_api .

# Stage 2: Production image
FROM alpine:latest

# Install tzdata and make
RUN apk add --no-cache tzdata make bash

# Set timezone
ENV TZ=Asia/Jakarta
RUN ln -sf /usr/share/zoneinfo/$TZ /etc/localtime && echo $TZ > /etc/timezone

# Create non-root user
RUN addgroup -g 1001 binarygroup && \
    adduser -D -u 1001 -G binarygroup userapp

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder --chown=userapp:binarygroup /app/vehicle_api .

# Copy Makefile if needed for migration
COPY --chown=userapp:binarygroup /app/Makefile .

# Create entrypoint script
COPY --chown=userapp:binarygroup <<EOF /app/entrypoint.sh
#!/bin/bash
set -e

echo "Running migrations..."
make migrate-up

echo "Starting application..."
./vehicle_api
EOF

# Make entrypoint executable
RUN chmod +x /app/entrypoint.sh

# Switch to non-root user
USER userapp

# Expose port
EXPOSE 8080

# Run entrypoint
CMD ["/app/entrypoint.sh"]
