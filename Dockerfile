# ── Stage 1: Build ─────────────────────────────────────────────
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy dependency files trước để tận dụng layer cache
COPY go.mod go.sum ./
RUN go mod download

# Copy toàn bộ source
COPY . .

# Build static binary — không phụ thuộc libc
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" -o server ./cmd/server

# ── Stage 2: Runtime ───────────────────────────────────────────
FROM --platform=linux/amd64 alpine:3.19

# ca-certificates: cần cho HTTPS calls (OTP provider, OAuth, Apple public keys)
# tzdata: cần cho time zone handling
# Tạo dedicated non-root user
RUN apk --no-cache add ca-certificates tzdata && \
    addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

# Copy chỉ binary từ builder
COPY --from=builder /app/server .

# Copy migrations nếu service chạy auto-migrate khi start
COPY --from=builder /app/migrations ./migrations

# Port auth service lắng nghe
EXPOSE 8080

# Health check — adjust endpoint nếu /health chưa tồn tại
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
    CMD wget --quiet --tries=1 --spider http://localhost:8080/health || exit 1

# Chạy non-root — security best practice
USER appuser

ENTRYPOINT ["./server"]
