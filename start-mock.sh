#!/bin/bash

# Script pour lancer Petites Annonces en mode MOCK

set -e

echo "🧪 Lancement du mode MOCK (données en mémoire)..."
echo ""

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$SCRIPT_DIR/backend"

echo "📦 Téléchargement des dépendances Go..."
go mod download

echo ""
echo "🚀 Démarrage du serveur..."
echo "   Frontend:     http://localhost:3000"
echo "   Backend API:  http://localhost:8080/api"
echo "   Health Check: http://localhost:8080/health"
echo ""
echo "⌨️  Appuyez sur Ctrl+C pour arrêter"
echo ""

export USE_MOCK_DB=true
go run main.go
