FROM golang:alpine AS builder

WORKDIR /app

# Download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o auth-server ./cmd/server/main.go

# Minimal production image
FROM alpine:latest

# Add CA certificates for HTTPS and tzdata for timezone support
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy the built binary
COPY --from=builder /app/auth-server .

EXPOSE 8080

CMD ["./auth-server"]
