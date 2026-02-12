# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Installer les dépendances PostgreSQL
RUN apk add --no-cache gcc musl-dev postgresql-dev

# Copier les fichiers
COPY . .

# Télécharger les dépendances
RUN go mod download

# Compiler
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o main .

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates postgresql-client

WORKDIR /app

# Copier l'exécutable depuis le builder
COPY --from=builder /app/main .
COPY --from=builder /app/.env.example .env

# Créer le répertoire uploads
RUN mkdir -p uploads

# Exposer le port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

CMD ["./main"]
