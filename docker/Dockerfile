# Stage 1: сборка
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Копируем go.mod/go.sum и скачиваем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь код
COPY . .

# Собираем бинарь
RUN go build -o main ./cmd/app

# Stage 2: runtime
FROM alpine:latest

WORKDIR /app

# Копируем бинарь из builder
COPY --from=builder /app/main .

# Копируем конфиги (если нужны)
COPY --from=builder /app/config ./config

# Экспонируем порт
EXPOSE 8080

# Команда запуска
CMD ["./main"]
