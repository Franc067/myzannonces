# 🧪 Mode Mock - Guide Rapide

## Activité des données en mémoire (sans BD)

### Option 1: Avec la variable d'environnement

```bash
cd backend
USE_MOCK_DB=true go run main.go
```

### Option 2: Avec le fichier .env

```bash
cd backend
cp .env.mock .env
go run main.go
```

## Accès

- **Frontend**: http://localhost:3000
- **API**: http://localhost:8080/api
- **Health Check**: http://localhost:8080/health

## Données de test incluses

### Utilisateur de test
- Email: `test@example.com`
- Mot de passe: `password123`

### Annonces de test (4 exemples)
1. Appartement à Zurich - 150,000 CHF
2. Voiture 2020 - 18,000 CHF
3. Offre emploi - 120,000 CHF
4. Laptop - 800 CHF

## Limitations du mode mock

- ❌ Pas de véritable persistance (données perdues au redémarrage)
- ❌ Pas de géolocalisation PostGIS
- ❌ Pas de Redis/cache avancé
- ❌ Photos uploadées retournent des URLs fictives

## Avantages

- ✅ Aucune configuration BD requise
- ✅ Démarrage instantané
- ✅ Parfait pour tester le UI/UX
- ✅ Facile à supprimer ou à modifier

## Supprimer le mode mock

Simplement supprimer le répertoire `backend/mocks/` ou modifier `.env`:

```bash
USE_MOCK_DB=false
```

---

**À utiliser pour le prototypage et les tests frontend uniquement!**
