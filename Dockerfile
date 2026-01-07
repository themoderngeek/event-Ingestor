# Stage 1: Builder
FROM golang:1.25.5-alpine AS builder

WORKDIR /app

# Download dependencies first to leverage Docker cache
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/main -ldflags="-s -w" ./cmd/api/main.go

# Stage 2: Runner
FROM gcr.io/distroless/static-debian11

WORKDIR /

COPY --from=builder /app/main /main

EXPOSE 8080

ENTRYPOINT ["/main"]
