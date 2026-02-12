# Petites Annonces - Plateforme Complète

Site de petites annonces avec recherche géolocalisée, filtrage avancé, et gestion multi-utilisateurs.

## 🚀 Stack Technologique

- **Backend**: Go + Gin + PostgreSQL + PostGIS + Redis
- **Frontend**: React + TypeScript + Vite
- **Base de données**: PostgreSQL avec extension PostGIS
- **Cache**: Redis
- **Stockage photos**: Local (dossier `/uploads`)
- **Déploiement**: Podman Compose / Kubernetes
- **Mode développement**: 🧪 **Mock en mémoire** (sans BD)

## 📋 Structure

```
petites-annonces/
├── backend/           # API Go
├── frontend/          # Application React
├── kubernetes/        # Manifests K8s
├── docker-compose.yml
└── README.md
```

## 🏃 Quick Start

### 🧪 Mode Mock (Sans BD - pour développement rapide)

```bash
# Option 1: Avec make
make mock-start

# Option 2: Direct
cd backend
USE_MOCK_DB=true go run main.go
```

Aucune configuration BD requise! Démarre avec données de test en mémoire.
➡️ Voir [MOCK_MODE.md](MOCK_MODE.md) pour les détails.

### 🐳 Avec Podman Compose

```bash
podman-compose up -d
```

L'application sera accessible à:
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- Adminer (DB) http://localhost:8081

### 💻 En local (développement)

#### Backend
```bash
cd backend
go mod download
go run main.go
```

#### Frontend
```bash
cd frontend
npm install
npm run dev
```

## 📚 Commands Utiles

```bash
make help            # Affiche toutes les commandes
make mock-start      # 🧪 Lance le mode mock
make docker-start    # 🐳 Lance Podman Compose
make dev-backend     # Backend avec hot-reload
make dev-frontend    # Frontend avec hot-reload
make build-all       # Compile tout
```

## 🔐 Sécurité

- ✅ JWT + Refresh tokens
- ✅ Bcrypt pour passwords
- ✅ CORS strict
- ✅ Rate limiting
- ✅ SQL injection prevention
- ✅ XSS protection
- ✅ HTTPS support
- ✅ Audit logs

## 📚 API Endpoints

### Auth
- `POST /api/auth/register` - Inscription
- `POST /api/auth/login` - Connexion
- `POST /api/auth/refresh` - Refresh token
- `POST /api/auth/logout` - Déconnexion

### Annonces
- `GET /api/annonces` - Lister (avec filtrage)
- `GET /api/annonces/:id` - Détail
- `POST /api/annonces` - Créer (auth required)
- `PUT /api/annonces/:id` - Modifier
- `DELETE /api/annonces/:id` - Supprimer
- `POST /api/annonces/:id/photos` - Upload photos

### Recherche
- `GET /api/search?q=...&category=...&distance=...&region=...` - Recherche avancée

### Utilisateurs
- `GET /api/users/profile` - Mon profil
- `PUT /api/users/profile` - Modifier profil
- `GET /api/users/:id/ratings` - Avis d'un utilisateur

## 🗄️ Base de Données

PostgreSQL avec PostGIS pour requêtes géospatiales.

Migrations automatiques au démarrage.

## 🚀 Déploiement K8s

```bash
kubectl apply -f kubernetes/
```

Voir `kubernetes/README.md` pour plus de détails.

---

**Version**: 1.0.0  
**Dernière mise à jour**: Février 2026
