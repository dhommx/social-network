FROM golang:1.25-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY backend ./backend

WORKDIR /app/backend
RUN CGO_ENABLED=1 GOOS=linux go build -o server .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /app/backend/server .
COPY --from=builder /app/backend/migrate.sql .

RUN mkdir -p uploads

EXPOSE 8080

CMD ["./server"]