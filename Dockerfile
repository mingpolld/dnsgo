# Stage 1: Build React frontend
FROM node:20-alpine AS frontend-builder

WORKDIR /build-frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build Go backend with embedded frontend (single binary)
FROM golang:1.25-bookworm AS backend-builder

WORKDIR /build-backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN rm -rf ./webui/dist
COPY --from=frontend-builder /build-frontend/dist ./webui/dist
RUN CGO_ENABLED=1 go build -ldflags="-s -w" -o dns ./cmd/server

# Stage 3: Minimal Runtime Image (Amazon Linux 2023 + Single Embedded Binary)
FROM amazonlinux:2023

WORKDIR /app

RUN dnf install -y ca-certificates tzdata curl-minimal && \
    dnf clean all && \
    rm -rf /var/cache/dnf

COPY --from=backend-builder /build-backend/dns /app/dns
COPY backend/config.ini /app/config.ini

RUN chmod +x /app/dns && mkdir -p /app/databases /app/logs

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD curl -fsS http://127.0.0.1:8080/health || exit 1

CMD ["/app/dns"]
