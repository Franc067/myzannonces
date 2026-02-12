#!/bin/bash

# Script pour lancer Petites Annonces avec Podman Compose

set -e

echo "🐳 Lancement avec Podman Compose..."
echo ""

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$SCRIPT_DIR"

podman-compose up -d

echo ""
echo "✅ Services démarrés!"
echo ""
echo "📍 URLs:"
echo "   Frontend:     http://localhost:3000"
echo "   Backend API:  http://localhost:8080/api"
echo "   Adminer DB:   http://localhost:8081"
echo ""
echo "🔐 Identifiants BD:"
echo "   User: postgres"
echo "   Pass: postgres"
echo "   DB: petites_annonces"
echo ""
echo "📋 Logs:"
echo "   podman-compose logs -f"
echo ""
echo "🛑 Pour arrêter:"
echo "   podman-compose down"
