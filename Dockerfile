# syntax=docker/dockerfile:1

# --- Build stage ---
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install build tools
RUN apk add --no-cache git build-base

# Cache go mod
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/api

# --- Runtime stage ---
FROM gcr.io/distroless/base-debian12 AS runtime

WORKDIR /

ENV PORT=8080
ENV DB_HOST=localhost
ENV DB_PORT=3306
ENV DB_USER=root
ENV DB_PASSWORD=
ENV DB_NAME=grocery_store

COPY --from=builder /app/server /server

EXPOSE 8080

USER 65532:65532

ENTRYPOINT ["/server"]


