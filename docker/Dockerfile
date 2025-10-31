# Stage 1: сборка
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Копируем go.mod и go.sum, скачиваем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем остальной код
COPY . .

# Собираем бинарь
RUN go build -o main ./cmd

# Stage 2: минимальный рантайм
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/main .
COPY config ./config

CMD ["./main"]
