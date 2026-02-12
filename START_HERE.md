⚡ **START HERE** - Démarrage Rapide
==================================

## 🧪 Option 1: Mode MOCK (Recommandé pour tester - AUCUNE CONFIG)

```bash
cd petites-annonces
make mock-start
```

**OU**

```bash
./start-mock.sh
```

**OU**

```bash
cd backend && USE_MOCK_DB=true go run main.go
```

→ Application prête en ~2 secondes!
→ Aucune BD, aucun Podman, aucune installation requise
→ Accèder à http://localhost:3000

---

## 🐳 Option 2: Mode Podman (Avec BD réelle)

```bash
podman-compose up -d
```

**OU**

```bash
./start-docker.sh
```

→ Démarrage: ~30 secondes
→ PostgreSQL + Redis + Frontend + Backend  
→ Données persistantes
→ Accèder à http://localhost:3000

---

## 💻 Option 3: Mode Local (Pour dev complet)

**Terminal 1 - Backend:**
```bash
cd backend
go mod download
USE_MOCK_DB=true go run main.go
```

**Terminal 2 - Frontend:**
```bash
cd frontend
npm install
npm run dev
```

---

## 📍 URLs

| Service | URL | Utilisateur | Mot de passe |
|---------|-----|-------------|--------------|
| Frontend | http://localhost:3000 | test@example.com | password123 |
| API Backend | http://localhost:8080/api |  |  |
| Health Check | http://localhost:8080/health |  |  |
| Adminer BD | http://localhost:8081 | postgres | postgres |

---

## 📚 Plus de Details

- Mode Mock:  voir [MOCK_MODE.md](MOCK_MODE.md)
- Architecture: voir [ARCHITECTURE.md](ARCHITECTURE.md)
- Setup complet: voir [MOCK_SETUP.md](MOCK_SETUP.md)
- README: voir [README.md](README.md)

---

## 🛑 Arrêter

```bash
# Mode mock: Ctrl+C
# Podman: podman-compose down
```

---

## ✨ Prochaines Étapes

1. Lancer le mode mock: `make mock-start`
2. Ouvrir http://localhost:3000
3. Se connecter avec test@example.com / password123
4. Explorer l'app et tester les features
5. Modifier le code et voir les changements
6. Quand prêt pour qualité: passer à Podman

---

**Besoin d'aide?** Voir les fichiers .md ou lancer `make help`
