FROM node:22-alpine AS builder

WORKDIR /app

COPY package*.json ./
RUN npm ci

COPY . .

# Accept API URLs as build-time args so they are baked into the JS bundle
ARG VITE_API_BASE=http://localhost:8080/api
ARG VITE_FILE_BASE=http://localhost:8080/
ARG VITE_WS_URL=ws://localhost:8080/ws
ENV VITE_API_BASE=$VITE_API_BASE
ENV VITE_FILE_BASE=$VITE_FILE_BASE
ENV VITE_WS_URL=$VITE_WS_URL

RUN npm run build

# ── Runtime ───────────────────────────────────────────────────────────────────
FROM node:22-alpine

WORKDIR /app

COPY --from=builder /app/dist ./dist
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/package*.json ./

EXPOSE 5173

CMD ["node_modules/.bin/vite", "preview", "--host", "0.0.0.0", "--port", "5173"]
