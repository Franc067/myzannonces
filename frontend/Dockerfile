FROM node:18-alpine AS builder

WORKDIR /app

# Copier les fichiers
COPY package*.json ./
RUN npm ci

COPY . .

# Builder l'application
RUN npm run build

# Production stage
FROM node:18-alpine

WORKDIR /app

# Installer serve pour servir l'app
RUN npm install -g serve

# Copier l'app depuis le builder
COPY --from=builder /app/dist ./dist

EXPOSE 3000

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:3000 || exit 1

CMD ["serve", "-s", "dist", "-l", "3000"]
