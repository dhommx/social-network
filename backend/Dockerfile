FROM golang:1.25-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# Use backend's own go.mod / go.sum (not the root-level ones)
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copy backend source into /app so the module root matches WORKDIR
COPY backend .

RUN CGO_ENABLED=1 GOOS=linux go build -o server .

# ── Runtime ───────────────────────────────────────────────────────────────────
FROM alpine:3.20

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /app/server .

RUN mkdir -p uploads

EXPOSE 8080

CMD ["./server"]
