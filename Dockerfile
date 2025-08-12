# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o clitask ./cmd/clitask

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

# Create non-root user
RUN addgroup -g 1000 -S clitask && \
    adduser -u 1000 -S clitask -G clitask

# Set working directory
WORKDIR /home/clitask

# Copy binary from builder
COPY --from=builder /app/clitask /usr/local/bin/clitask

# Create data directory
RUN mkdir -p /home/clitask/.clitask && \
    chown -R clitask:clitask /home/clitask

# Switch to non-root user
USER clitask

# Set environment variables
ENV CLITASK_DATA_DIR=/home/clitask/.clitask

# Volume for persistent data
VOLUME ["/home/clitask/.clitask"]

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD clitask version || exit 1

# Default command
ENTRYPOINT ["clitask"]
CMD ["--help"]
