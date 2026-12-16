# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o main .
RUN go build -o disaster-backup ./cmd/disaster-backup

# Run stage
FROM alpine:latest
RUN apk add --no-cache ca-certificates postgresql-client
WORKDIR /app
COPY --from=builder /app/main .
COPY --from=builder /app/disaster-backup .
COPY .env .

EXPOSE 8080
CMD ["./main"]
