# ===== Stage 1: Build =====
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git ca-certificates

# Copy go mod files and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=1 GOOS=linux go build -o /todo-server .

# ===== Stage 2: Runtime =====
FROM alpine:3.21

WORKDIR /app

# Install ca-certificates and libc for CGO (go-sqlite3)
RUN apk --no-cache add ca-certificates libstdc++

# Copy the binary from builder
COPY --from=builder /todo-server /app/todo-server

# Expose port
EXPOSE 8081

# Run the server
CMD ["/app/todo-server"]
