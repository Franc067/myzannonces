package services

import (
	"mime/multipart"

	"github.com/redis/go-redis/v9"
	"github.com/taarifr5/petites-annonces/models"
	"gorm.io/gorm"
)

// IAuthService interface pour l'authentification
type IAuthService interface {
	Register(req *models.RegisterRequest) (*models.User, error)
	Login(email, password string) (*models.AuthResponse, error)
	GenerateAccessToken(userID string) (string, error)
	GenerateRefreshToken(userID string) (string, error)
	VerifyToken(tokenString string) (string, error)
	RefreshAccessToken(refreshToken string) (string, error)
	GetUser(userID string) (*models.User, error)
	UpdateUser(userID string, updates *models.User) (*models.User, error)
	Logout(userID string) error
}

// IAnnounceService interface pour les annonces
type IAnnounceService interface {
	CreateAnnounce(userID string, req *models.CreateAnnounceRequest) (*models.Annonce, error)
	GetAnnounce(announceID string) (*models.Annonce, error)
	ListAnnounces(page, pageSize int, status string) ([]models.Annonce, int64, error)
	UpdateAnnounce(userID, announceID string, req *models.UpdateAnnounceRequest) (*models.Annonce, error)
	DeleteAnnounce(userID, announceID string) error
	AddFavorite(userID, announceID string) error
	RemoveFavorite(userID, announceID string) error
	GetFavorites(userID string, page, pageSize int) ([]models.Annonce, int64, error)
	AddRating(userID, announceID, ratedUserID string, score int, comment string) (*models.Rating, error)
	GetAnnounceRatings(announceID string) ([]models.Rating, error)
	CalculateDistance(lat1, lon1, lat2, lon2 float64) float64
	AddPhoto(announceID string, photoURL string) error
	InvalidateCache(announceID string) error
}

// ISearchService interface pour les recherches
type ISearchService interface {
	Search(req *models.SearchRequest) (*models.PageResponse, error)
	GetSavedSearches(userID string) ([]models.SavedSearch, error)
	CreateSavedSearch(userID, name string, query models.JSONMap, notifyNew bool) (*models.SavedSearch, error)
	DeleteSavedSearch(userID, searchID string) error
	ExecuteSavedSearch(searchID string, page int) (*models.PageResponse, error)
}

// IUploadService interface pour les uploads
type IUploadService interface {
	UploadPhoto(file *multipart.FileHeader) (string, error)
	DeletePhoto(photoURL string) error
}

// Assurer que les implémentations réelles satisfont les interfaces
var (
	_ IAuthService     = (*AuthService)(nil)
	_ IAnnounceService = (*AnnounceService)(nil)
	_ ISearchService   = (*SearchService)(nil)
	_ IUploadService   = (*UploadService)(nil)
)

// NewAuthService crée une instance du service AuthService
func NewAuthService(db *gorm.DB) IAuthService {
	return &AuthService{db: db}
}

// NewAnnounceService crée une instance du service AnnounceService
func NewAnnounceService(db *gorm.DB, redis *redis.Client) IAnnounceService {
	return &AnnounceService{db: db, redis: redis}
}

// NewSearchService crée une instance du service SearchService
func NewSearchService(db *gorm.DB) ISearchService {
	return &SearchService{db: db}
}

// NewUploadService crée une instance du service UploadService
func NewUploadService() IUploadService {
	return &UploadService{uploadDir: "./uploads"}
}
