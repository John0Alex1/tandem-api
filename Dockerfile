# syntax=docker/dockerfile:1

# ── Etapa 1: builder ─────────────────────────────────────────────
# Compila el código Go y genera un binario estático.
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Dependencias primero para aprovechar la cache de capas.
COPY go.mod go.sum ./
RUN go mod download

# Código fuente y compilación del binario estático.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server .

# ── Etapa 2: runner ──────────────────────────────────────────────
# Imagen mínima: solo el binario, sin código fuente ni toolchain.
FROM alpine:3.20 AS runner

# Certificados raíz para llamadas TLS (Postgres).
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Usuario no root.
RUN addgroup -S app && adduser -S app -G app
USER app

# Solo se copia el binario desde la etapa builder.
COPY --from=builder /app/server /app/server

# El puerto efectivo se define con la env HTTP_PORT.
EXPOSE 8080

ENTRYPOINT ["/app/server"]
