# Architecture - Mode Mock vs Real DB

## 🧪 Mode Mock

### Structure

```
backend/
├── mocks/              # Services simulés en mémoire
│   ├── auth_service.go
│   ├── announce_service.go
│   ├── search_service.go
│   └── upload_service.go
├── services/
│   ├── interfaces.go    # Contrats adhérés par Mock ET Real
│   ├── auth_service.go
│   ├── announce_service.go
│   └── ...
└── main.go             # Bascule Mock/Real selon USE_MOCK_DB
```

### Comment ça fonctionne

1. **Interfaces centralisées** (`services/interfaces.go`):
   - `IAuthService`
   - `IAnnounceService`
   - `ISearchService`
   - `IUploadService`

2. **Deux implémentations** pour chaque interface:
   - **Mock** (`mocks/X_service.go`): Données en mémoire
   - **Real** (`services/X_service.go`): DB PostgreSQL

3. **Switch en main.go**:
   ```go
   if useMockDB := os.Getenv("USE_MOCK_DB") == "true" {
       authService = mocks.NewMockAuthService()
   } else {
       authService = services.NewAuthService(db)
   }
   ```

4. **Handlers ne connaissent pas la différence**:
   ```go
   handler := handlers.NewAuthHandler(authService) // Interface!
   ```

## 📊 Données Mock

### Utilisateurs

```
id:    test-user-1
email: test@example.com
pwd:   password123
name:  Test User
```

### Annonces de test

1. **Appartement Zurich** - 150,000 CHF
   - 2 pièces, 60 m²
   - Lumineux, parking

2. **Voiture 2020** - 18,000 CHF
   - Toyota Corolla
   - 80,000 km

3. **Offre Emploi** - 120,000 CHF
   - Développeur Go
   - Zurich

4. **Laptop** - 800 CHF
   - HP EliteBook
   - 16GB RAM, SSD 512GB

## 🔄 Flux Requête

### Mode Mock
```
Client HTTP
    ↓
Handler (auth_handler.go)
    ↓
Mock Service (mock/auth_service.go) ← Interface IAuthService
    ↓
Map en mémoire
    ↓
Réponse JSON
```

### Mode Real DB
```
Client HTTP
    ↓
Handler (auth_handler.go)
    ↓
Real Service (services/auth_service.go) ← Interface IAuthService
    ↓
PostgreSQL Driver
    ↓
PostgreSQL DB
    ↓
Réponse JSON
```

## ✅ Avantages de cette Architecture

1. **Testabilité**: Conditions sans modifier le code
2. **Flexibilité**: Ajouter ou modifier les mocks facilement
3. **Isolé**: `backend/mocks/` peut être supprimé pour la production
4. **Pratique**: Développement UI/UX sans infrastructure DB
5. **Rapide**: Zéro config, zéro migration SQL

## ❌ Limitations Mock

| Aspect | Mock | Real |
|--------|------|------|
| Persistance | Perdue au redémarrage | Permanent |
| Concurrence | limite (~1 utilisateur) | Multi-utilisateurs |
| Géolocalisation | Simulation | PostGIS natif |
| Transactions | Non | Oui (ACID) |
| Indexes | Non | Oui |

## 🚀 Passage à la Production

1. Supprimer `backend/mocks/` (optionnel)
2. Définir `USE_MOCK_DB=false` (ou ne pas le set)
3. Configurer PostgreSQL/Redis
4. Lancer avec podman-compose ou K8s

## 📝 Ajouter une nouvelle Feature

### Étape 1: Définir l'interface
```go
// services/interfaces.go
type IMyService interface {
    Do() error
}
```

### Étape 2: Mock d'abord
```go
// mocks/my_service.go
func (s *MockMyService) Do() error {
    // Logique simple
}
```

### Étape 3: Tester le UI
```bash
USE_MOCK_DB=true go run main.go
# Accéder à http://localhost:3000
```

### Étape 4: Impl réelle
```go
// services/my_service.go
func (s *MyService) Do() error {
    // Vraie logique avec DB
}
```

### Étape 5: Deploy
```bash
podman-compose up -d
```

---

Cette architecture valorise **rapidité de développement** ET **solidité** pour la production.
