# Multi-stage production build for Golang Backend
FROM golang:alpine AS builder

ENV GOTOOLCHAIN=auto
WORKDIR /app

# Install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /satya-api ./cmd/api/main.go

# Production Minimal Runtime Stage
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Jakarta

WORKDIR /app

COPY --from=builder /satya-api /app/satya-api
COPY db/migrations /app/db/migrations

EXPOSE 8080

CMD ["/app/satya-api"]
