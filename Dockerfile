FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git gcc musl-dev

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build application
RUN go build -o main ./cmd/api

# Final stage
FROM alpine:latest

RUN apk add --no-cache ca-certificates docker-cli

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/main .
COPY --from=builder /app/.env.example ./.env

# Create uploads directory
RUN mkdir -p /app/uploads

EXPOSE 8080

CMD ["./main"]