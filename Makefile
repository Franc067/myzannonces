.PHONY: help mock-start mock-stop docker-start docker-stop dev-frontend dev-backend

help: ## Affiche cette aide
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Mode Mock (développement rapide)
mock-start: ## 🧪 Démarre le serveur en mode MOCK (données en mémoire)
	cd backend && USE_MOCK_DB=true go run main.go

mock-stop: ## ⛔ Arrête le serveur mock
	@pkill -f "USE_MOCK_DB=true go run" || echo "Aucun processus mock en cours"

# Docker Compose → Podman Compose
docker-start: ## 🐳 Démarre avec Podman Compose (BD + Redis)
	podman-compose up -d

docker-stop: ## 🛑 Arrête Podman Compose
	podman-compose down

docker-logs: ## 📋 Affiche les logs Podman
	podman-compose logs -f

# Développement
dev-backend: ## 🔧 Lance le backend avec hot-reload (nécessite air)
	cd backend && air

dev-frontend: ## ⚛️  Lance le frontend avec hot-reload
	cd frontend && npm run dev

dev-all: ## 🚀 Lance backend + frontend (deux terminaux séparés)
	@echo "Lancez ces deux commandes dans des terminaux séparés:"
	@echo "1. make dev-backend"
	@echo "2. make dev-frontend"

# Setup
setup: ## 📦 Configure le projet (télécharge les dépendances)
	cd backend && go mod download
	cd frontend && npm install

# Tests
test-backend: ## ✅ Lance les tests Go
	cd backend && go test ./...

# Build
build-backend: ## 🏗️  Compile le backend
	cd backend && CGO_ENABLED=1 go build -o ../bin/petites-annonces-backend

build-frontend: ## 🏗️  Compile le frontend
	cd frontend && npm run build

build-all: build-backend build-frontend ## 🏗️  Compile tout

# Nettoyage
clean: ## 🧹 Supprime les fichiers générés
	rm -rf bin/
	rm -rf frontend/dist/
	rm -rf backend/petites-annonces-backend
	podman-compose down -v

# Helpful Info
info: ## ℹ️  Affiche les URLs d'accès
	@echo "🚀 ENDPOINTS"
	@echo "Frontend:     http://localhost:3000"
	@echo "Backend API:  http://localhost:8080/api"
	@echo "Health Check: http://localhost:8080/health"
	@echo "Adminer DB:   http://localhost:8081"
