package services
package services

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/redis/go-redis/v9"
	"github.com/taarifr5/petites-annonces/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB
var RedisClient *redis.Client

// InitDB initialise la connexion à la base de données PostgreSQL
func InitDB() (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "postgres"),
		getEnv("DB_NAME", "petites_annonces"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})



































































}	return defaultValue	}		}			return intVal		if intVal, err := strconv.Atoi(value); err == nil {	if value := os.Getenv(key); value != "" {func getEnvInt(key string, defaultValue int) int {}	return defaultValue	}		return value	if value := os.Getenv(key); value != "" {func getEnv(key, defaultValue string) string {}	return nil	log.Println("✅ Migrations exécutées")	db.Exec("CREATE EXTENSION IF NOT EXISTS postgis")	db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"")	// Créer les extensions PostgreSQL si nécessaire	}		return err	); err != nil {		&models.AuditLog{},		&models.Message{},		&models.SavedSearch{},		&models.Favorite{},		&models.Comment{},		&models.Rating{},		&models.Annonce{},		&models.User{},	if err := db.AutoMigrate(	// Créer les modèles (auto-migration)func runMigrations(db *gorm.DB) error {// runMigrations exécute les migrations de la base de données}	return client, nil	log.Println("✅ Connexion Redis établie")	RedisClient = client	})		DB:       0,		Password: getEnv("REDIS_PASSWORD", ""),		Addr:     fmt.Sprintf("%s:%s", getEnv("REDIS_HOST", "localhost"), getEnv("REDIS_PORT", "6379")),	client := redis.NewClient(&redis.Options{func InitRedis() (*redis.Client, error) {// InitRedis initialise la connexion à Redis}	return db, nil	log.Println("✅ Connexion BD établie")	}		return nil, fmt.Errorf("erreur migrations: %w", err)	if err := runMigrations(db); err != nil {	// Auto migration	DB = db	}		return nil, fmt.Errorf("erreur connexion BD: %w", err)	if err != nil {