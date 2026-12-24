# ── Stage 1: Build ────────────────────────────────────────────────────────────
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy dependency files first — Docker caches this layer
# so go mod download only re-runs when go.mod or go.sum changes
COPY go.mod go.sum ./
RUN go mod download

# Copy all source files
COPY . .

# Build a statically linked binary (no CGO, works in any Linux container)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o newsapi .

# ── Stage 2: Run ─────────────────────────────────────────────────────────────
# Use a minimal Alpine image — final image is ~15MB instead of ~800MB
FROM alpine:3.19

WORKDIR /app

# Add CA certificates so the app can make HTTPS calls to NewsAPI
RUN apk --no-cache add ca-certificates tzdata

# Copy only the compiled binary from the builder stage
COPY --from=builder /app/newsapi .

EXPOSE 8080

# Run as non-root user for security
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

CMD ["./newsapi"]
