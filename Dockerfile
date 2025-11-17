# --- Stage 1: Build image ---
FROM golang:1.24.3-alpine AS builder

RUN apk add --no-cache git bash

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the binary
# -o sets output location
# -ldflags "-s -w" strips debug info for smaller binary
RUN go build -ldflags="-s -w" -o /app/bin/app ./cmd/api

# --- Stage 2: Final image ---
FROM alpine:3.22

# Install CA certificates, required for alpine image
RUN apk add --no-cache ca-certificates

# Set working dir
WORKDIR /app

# Copy the binary from the builder
COPY --from=builder /app/bin/app .

# Expose port
EXPOSE 8080

# Command to run the app
ENTRYPOINT ["./app"]
