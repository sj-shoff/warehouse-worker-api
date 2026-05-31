FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o warehouse-worker-api ./cmd/warehouse-worker-api

FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/warehouse-worker-api .
COPY --from=builder /app/migrations ./migrations

EXPOSE 7920

ENTRYPOINT ["./warehouse-worker-api"]
