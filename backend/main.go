package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/taarifr5/petites-annonces/handlers"
	"github.com/taarifr5/petites-annonces/middleware"
	"github.com/taarifr5/petites-annonces/mocks"
	"github.com/taarifr5/petites-annonces/services"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("Pas de fichier .env trouvé, utilisation des variables d'environnement")
	}
}

func main() {
	useMockDB := os.Getenv("USE_MOCK_DB") == "true"
	port := getEnv("SERVER_PORT", "8080")

	var authService services.IAuthService
	var announceService services.IAnnounceService
	var searchService services.ISearchService
	var uploadService services.IUploadService

	if useMockDB {
		log.Println("🧪 Mode MOCK activé - données en mémoire")
		mockAnnounceSvc := mocks.NewMockAnnounceService()
		authService = mocks.NewMockAuthService()
		announceService = mockAnnounceSvc
		searchService = mocks.NewMockSearchService(mockAnnounceSvc)
		uploadService = mocks.NewMockUploadService()
	} else {
		log.Println("📊 Mode BASE DE DONNEES activé")
		db, err := services.InitDB()
		if err != nil {
			log.Fatalf("Erreur d'initialisation BD: %v", err)
		}

		redisClient, err := services.InitRedis()
		if err != nil {
			log.Fatalf("Erreur d'initialisation Redis: %v", err)
		}

		authService = services.NewAuthService(db)
		announceService = services.NewAnnounceService(db, redisClient)
		searchService = services.NewSearchService(db)
		uploadService = services.NewUploadService()
	}

	gin.SetMode(getEnv("SERVER_ENV", "development"))
	router := gin.Default()

	router.Use(middleware.CORS())
	router.Use(middleware.RateLimiter())
	router.Use(middleware.LoggingMiddleware())

	// Routes publiques
	public := router.Group("/api")
	{
		auth := public.Group("/auth")
		{
			auth.POST("/register", handlers.NewAuthHandler(authService).Register)
			auth.POST("/login", handlers.NewAuthHandler(authService).Login)
			auth.POST("/refresh", handlers.NewAuthHandler(authService).RefreshToken)
		}

		announces := public.Group("/annonces")
		{
			announces.GET("", handlers.NewAnnounceHandler(announceService).ListAnnounces)
			announces.GET("/:id", handlers.NewAnnounceHandler(announceService).GetAnnounce)
			announces.GET("/:id/ratings", handlers.NewAnnounceHandler(announceService).GetAnnounceRatings)
		}

		search := public.Group("/search")
		{
			search.GET("", handlers.NewSearchHandler(searchService).Search)
		}

		router.Static("/uploads", "./uploads")
	}

	// Routes protégées
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		announces := protected.Group("/annonces")
		{
			announces.POST("", handlers.NewAnnounceHandler(announceService).CreateAnnounce)
			announces.PUT("/:id", handlers.NewAnnounceHandler(announceService).UpdateAnnounce)
			announces.DELETE("/:id", handlers.NewAnnounceHandler(announceService).DeleteAnnounce)
			announces.POST("/:id/photos", handlers.NewUploadHandler(uploadService).UploadPhotos)
		}

		user := protected.Group("/users")
		{
			user.GET("/profile", handlers.NewUserHandler(authService).GetProfile)
			user.PUT("/profile", handlers.NewUserHandler(authService).UpdateProfile)
			user.POST("/logout", handlers.NewAuthHandler(authService).Logout)
		}

		favorites := protected.Group("/favorites")
		{
			favorites.GET("", handlers.NewAnnounceHandler(announceService).GetFavorites)
			favorites.POST("/:announce_id", handlers.NewAnnounceHandler(announceService).AddFavorite)
			favorites.DELETE("/:announce_id", handlers.NewAnnounceHandler(announceService).RemoveFavorite)
		}

		saved := protected.Group("/saved-searches")
		{
			saved.GET("", handlers.NewSearchHandler(searchService).GetSavedSearches)
			saved.POST("", handlers.NewSearchHandler(searchService).CreateSavedSearch)
			saved.DELETE("/:id", handlers.NewSearchHandler(searchService).DeleteSavedSearch)
		}

		messages := protected.Group("/messages")
		{
			messages.GET("", handlers.NewMessageHandler(authService).GetMessages)
			messages.POST("/:user_id", handlers.NewMessageHandler(authService).SendMessage)
			messages.PUT("/:id/read", handlers.NewMessageHandler(authService).MarkAsRead)
		}

		ratings := protected.Group("/ratings")
		{
			ratings.POST("", handlers.NewAnnounceHandler(announceService).AddRating)
		}
	}

	router.GET("/health", func(c *gin.Context) {
		mode := "production"
		if useMockDB {
			mode = "mock"
		}
		c.JSON(200, gin.H{"status": "ok", "mode": mode})
	})

	if err := os.MkdirAll("./uploads", os.ModePerm); err != nil {
		log.Fatalf("Erreur création répertoire uploads: %v", err)
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	modeText := map[bool]string{true: "🧪 MOCK", false: "📊 DATABASE"}[useMockDB]
	log.Printf("🚀 Serveur démarré sur http://localhost:%s (%s)", port, modeText)

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Fatalf("Erreur arrêt serveur: %v", err)
		}
		log.Println("Serveur arrêté")
	}()

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Erreur serveur: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

	// Initialiser Gin
	gin.SetMode(getEnv("SERVER_ENV", "development"))
	router := gin.Default()

	// Middleware
	router.Use(middleware.CORS())
	router.Use(middleware.RateLimiter())
	router.Use(middleware.LoggingMiddleware())

	// Routes publiques
	public := router.Group("/api")
	{
		// Authentication
		auth := public.Group("/auth")
		{
			auth.POST("/register", handlers.NewAuthHandler(authService.(interface {
				Register(*handlers.MockRegisterRequest) (*handlers.MockUser, error)
			})).Register)
			auth.POST("/login", handlers.NewAuthHandler(authService.(interface {
				Login(string, string) (*handlers.MockAuthResponse, error)
			})).Login)
			auth.POST("/refresh", handlers.NewAuthHandler(authService.(interface {
				RefreshAccessToken(string) (string, error)
			})).RefreshToken)
		}

		// Annonces publiques
		announces := public.Group("/annonces")
		{
			announces.GET("", handlers.NewAnnounceHandler(announceService).ListAnnounces)
			announces.GET("/:id", handlers.NewAnnounceHandler(announceService).GetAnnounce)
			announces.GET("/:id/ratings", handlers.NewAnnounceHandler(announceService).GetAnnounceRatings)
		}

		// Recherche
		search := public.Group("/search")
		{
			search.GET("", handlers.NewSearchHandler(searchService).Search)
		}

		// Photos
		router.Static("/uploads", "./uploads")
	}

	// Routes protégées
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		announces := protected.Group("/annonces")
		{
			announces.POST("", handlers.NewAnnounceHandler(announceService).CreateAnnounce)
			announces.PUT("/:id", handlers.NewAnnounceHandler(announceService).UpdateAnnounce)
			announces.DELETE("/:id", handlers.NewAnnounceHandler(announceService).DeleteAnnounce)
			announces.POST("/:id/photos", handlers.NewUploadHandler(uploadService).UploadPhotos)
		}

		user := protected.Group("/users")
		{
			user.GET("/profile", handlers.NewUserHandler(authService).GetProfile)
			user.PUT("/profile", handlers.NewUserHandler(authService).UpdateProfile)
			user.POST("/logout", handlers.NewAuthHandler(authService).Logout)
		}

		favorites := protected.Group("/favorites")
		{
			favorites.GET("", handlers.NewAnnounceHandler(announceService).GetFavorites)
			favorites.POST("/:announce_id", handlers.NewAnnounceHandler(announceService).AddFavorite)
			favorites.DELETE("/:announce_id", handlers.NewAnnounceHandler(announceService).RemoveFavorite)
		}

		saved := protected.Group("/saved-searches")
		{
			saved.GET("", handlers.NewSearchHandler(searchService).GetSavedSearches)
			saved.POST("", handlers.NewSearchHandler(searchService).CreateSavedSearch)
			saved.DELETE("/:id", handlers.NewSearchHandler(searchService).DeleteSavedSearch)
		}

		messages := protected.Group("/messages")
		{
			messages.GET("", handlers.NewMessageHandler(authService).GetMessages)
			messages.POST("/:user_id", handlers.NewMessageHandler(authService).SendMessage)
			messages.PUT("/:id/read", handlers.NewMessageHandler(authService).MarkAsRead)
		}

		ratings := protected.Group("/ratings")
		{
			ratings.POST("", handlers.NewAnnounceHandler(announceService).AddRating)
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		mode := "production"
		if useMockDB {
			mode = "mock"
		}
		c.JSON(200, gin.H{"status": "ok", "mode": mode})
	})

	// Créer le répertoire uploads
	if err := os.MkdirAll("./uploads", os.ModePerm); err != nil {
		log.Fatalf("Erreur création répertoire uploads: %v", err)
	}

	// Démarrer le serveur
	port := getEnv("SERVER_PORT", "8080")
	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	log.Printf("🚀 Serveur démarré sur http://localhost:%s (mode: %s)", port, map[bool]string{true: "mock", false: "db"}[useMockDB])

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Fatalf("Erreur arrêt serveur: %v", err)
		}
		log.Println("Serveur arrêté")
	}()

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Erreur serveur: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
















































































































































































}	return defaultValue	}		return value	if value := os.Getenv(key); value != "" {func getEnv(key, defaultValue string) string {}	}		log.Fatalf("Erreur serveur: %v", err)	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {	}()		log.Println("Serveur arrêté")		}			log.Fatalf("Erreur arrêt serveur: %v", err)		if err := server.Shutdown(ctx); err != nil {		defer cancel()		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)		<-sigChan		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)		sigChan := make(chan os.Signal, 1)	go func() {	// Graceful shutdown	log.Printf("🚀 Serveur démarré sur http://localhost:%s", port)	}		Handler: router,		Addr:    ":" + port,	server := &http.Server{	port := getEnv("SERVER_PORT", "8080")	// Démarrer le serveur	}		log.Fatalf("Erreur création répertoire uploads: %v", err)	if err := os.MkdirAll("./uploads", os.ModePerm); err != nil {	// Créer le répertoire uploads s'il n'existe pas	})		c.JSON(200, gin.H{"status": "ok"})	router.GET("/health", func(c *gin.Context) {	// Health check	}		}			ratings.POST("", handlers.NewAnnounceHandler(announceService).AddRating)		{		ratings := protected.Group("/ratings")		// Ratings		}			messages.PUT("/:id/read", handlers.NewMessageHandler(authService).MarkAsRead)			messages.POST("/:user_id", handlers.NewMessageHandler(authService).SendMessage)			messages.GET("", handlers.NewMessageHandler(authService).GetMessages)		{		messages := protected.Group("/messages")		// Messages		}			saved.DELETE("/:id", handlers.NewSearchHandler(searchService).DeleteSavedSearch)			saved.POST("", handlers.NewSearchHandler(searchService).CreateSavedSearch)			saved.GET("", handlers.NewSearchHandler(searchService).GetSavedSearches)		{		saved := protected.Group("/saved-searches")		// Recherches sauvegardées		}			favorites.DELETE("/:announce_id", handlers.NewAnnounceHandler(announceService).RemoveFavorite)			favorites.POST("/:announce_id", handlers.NewAnnounceHandler(announceService).AddFavorite)			favorites.GET("", handlers.NewAnnounceHandler(announceService).GetFavorites)		{		favorites := protected.Group("/favorites")		// Favoris		}			user.POST("/logout", handlers.NewAuthHandler(authService).Logout)			user.PUT("/profile", handlers.NewUserHandler(authService).UpdateProfile)			user.GET("/profile", handlers.NewUserHandler(authService).GetProfile)		{		user := protected.Group("/users")		// Utilisateur		}			announces.POST("/:id/photos", handlers.NewUploadHandler(uploadService).UploadPhotos)			announces.DELETE("/:id", handlers.NewAnnounceHandler(announceService).DeleteAnnounce)			announces.PUT("/:id", handlers.NewAnnounceHandler(announceService).UpdateAnnounce)			announces.POST("", handlers.NewAnnounceHandler(announceService).CreateAnnounce)		{		announces := protected.Group("/annonces")		// Annonces (CRUD complet)	{	protected.Use(middleware.AuthMiddleware())	protected := router.Group("/api")	// Routes protégées	}		router.Static("/uploads", "./uploads")		// Photos (lecture)		}			search.GET("", handlers.NewSearchHandler(searchService).Search)		{		search := public.Group("/search")		// Recherche		}			announces.GET("/:id/ratings", handlers.NewAnnounceHandler(announceService).GetAnnounceRatings)			announces.GET("/:id", handlers.NewAnnounceHandler(announceService).GetAnnounce)			announces.GET("", handlers.NewAnnounceHandler(announceService).ListAnnounces)		{		announces := public.Group("/annonces")		// Annonces publiques (lecture)		}			auth.POST("/refresh", handlers.NewAuthHandler(authService).RefreshToken)			auth.POST("/login", handlers.NewAuthHandler(authService).Login)			auth.POST("/register", handlers.NewAuthHandler(authService).Register)		{		auth := public.Group("/auth")		// Authentication	{	public := router.Group("/api")	// Routes publiques	router.Use(middleware.LoggingMiddleware())	router.Use(middleware.RateLimiter())	router.Use(middleware.CORS())	// Middleware	router := gin.Default()	gin.SetMode(getEnv("SERVER_ENV", "development"))	// Initialiser Gin	uploadService := services.NewUploadService()	searchService := services.NewSearchService(db)	announceService := services.NewAnnounceService(db, redisClient)	authService := services.NewAuthService(db)	// Initialiser les services	}		log.Fatalf("Erreur d'initialisation Redis: %v", err)	if err != nil {	redisClient, err := services.InitRedis()	// Initialiser Redis	}		log.Fatalf("Erreur d'initialisation BD: %v", err)	if err != nil {	db, err := services.InitDB()	// Initialiser la base de donnéesfunc main() {}	}		log.Println("Pas de fichier .env trouvé, utilisation des variables d'environnement")	if err := godotenv.Load(); err != nil {	// Charger les variables d'environnementfunc init() {)	"github.com/taarifr5/petites-annonces/services"	"github.com/taarifr5/petites-annonces/middleware"	"github.com/taarifr5/petites-annonces/handlers"	"github.com/joho/godotenv"	"github.com/gin-gonic/gin"	"time"	"syscall"	"os/signal"	"os"	"net/http"	"log"	"fmt"