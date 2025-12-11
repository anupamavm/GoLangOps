# ================================
# 1. Build Stage
# ================================
FROM golang:1.22 AS builder

WORKDIR /app

# Cache go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy entire project
COPY . .

# Build the Go binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/api

# ================================
# 2. Final Production Image
# ================================
FROM gcr.io/distroless/base-debian12

# Set working directory
WORKDIR /

# Copy the compiled binary from builder
COPY --from=builder /app/server /server

# Expose API port
EXPOSE 8080

# Run server
ENTRYPOINT ["/server"]
