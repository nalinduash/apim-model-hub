# Build stage
FROM golang:1.25.7-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o modelhub .

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

# Create non-root user and group
RUN addgroup -g 10001 modelhub && \
    adduser -u 10001 -G modelhub -h /app -D modelhub

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/modelhub .

# Create storage directory and set ownership
RUN mkdir -p /app/storage && \
    chown -R modelhub:modelhub /app

# Expose port
EXPOSE 8080

# Switch to non-root user
USER 10001

# Run the application
CMD ["./modelhub"]
