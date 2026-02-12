package mocks
package mocks

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/taarifr5/petites-annonces/models"
)

// MockSearchService fournit les recherches en mémoire
type MockSearchService struct {
	mu            sync.Mutex
	savedSearches map[string]*models.SavedSearch
	announces     *MockAnnounceService
}

func NewMockSearchService(announces *MockAnnounceService) *MockSearchService {
	return &MockSearchService{
		savedSearches: make(map[string]*models.SavedSearch),
		announces:     announces,
	}
}

func (s *MockSearchService) Search(req *models.SearchRequest) (*models.PageResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Récupérer toutes les annonces
	all := s.announces.announces
	var results []models.Annonce

	for _, announce := range all {
		if announce.Status != "active" {
			continue
		}

		// Filtre par région
		if req.Region != "" && announce.Region != req.Region {
			continue
		}

		// Filtre par catégorie
		if req.Category != "" && announce.Category != req.Category {
			continue
		}

		// Filtre par prix

































































































































}	return false	}		}			return true		if text[i:i+len(query)] == query {	for i := 0; i <= len(text)-len(query); i++ {func contains(text, query string) bool {// Utilitaires}	return s.Search(req)	}		PageSize: 20,		Page:     page,	req := &models.SearchRequest{	}		return nil, fmt.Errorf("recherche non trouvée")	if !exists {	s.mu.Unlock()	search, exists := s.savedSearches[searchID]	s.mu.Lock()func (s *MockSearchService) ExecuteSavedSearch(searchID string, page int) (*models.PageResponse, error) {}	return nil	delete(s.savedSearches, searchID)	}		return fmt.Errorf("permission refusée")	if search.UserID != userID {	}		return fmt.Errorf("recherche non trouvée")	if !exists {	search, exists := s.savedSearches[searchID]	defer s.mu.Unlock()	s.mu.Lock()func (s *MockSearchService) DeleteSavedSearch(userID, searchID string) error {}	return savedSearch, nil	s.savedSearches[savedSearch.ID] = savedSearch	}		UpdatedAt: time.Now(),		CreatedAt: time.Now(),		NotifyNew: notifyNew,		Query:     query,		Name:      name,		UserID:    userID,		ID:        uuid.New().String(),	savedSearch := &models.SavedSearch{	defer s.mu.Unlock()	s.mu.Lock()func (s *MockSearchService) CreateSavedSearch(userID, name string, query models.JSONMap, notifyNew bool) (*models.SavedSearch, error) {}	return searches, nil	}		}			searches = append(searches, *search)		if search.UserID == userID {	for _, search := range s.savedSearches {	var searches []models.SavedSearch	defer s.mu.Unlock()	s.mu.Lock()func (s *MockSearchService) GetSavedSearches(userID string) ([]models.SavedSearch, error) {}	}, nil		Data:     results[start:end],		PageSize: req.PageSize,		Page:     req.Page,		Total:    total,	return &models.PageResponse{	}		end = len(results)	if end > len(results) {	}		}, nil			Data:     []models.Announce{},			PageSize: req.PageSize,			Page:     req.Page,			Total:    total,		return &models.PageResponse{	if start > len(results) {	end := start + req.PageSize	start := (req.Page - 1) * req.PageSize	}		req.PageSize = 20	if req.PageSize < 1 {	}		req.Page = 1	if req.Page < 1 {	// Pagination	total := int64(len(results))	}		results = append(results, *announce)		}			}				continue			if !hasQuery {			}				hasQuery = true			if contains(announce.Title, req.Query) || contains(announce.Description, req.Query) {			hasQuery := false		if req.Query != "" {		// Recherche texte simple		}			continue		if req.MaxPrice > 0 && announce.Price > req.MaxPrice {		}			continue		if req.MinPrice > 0 && announce.Price < req.MinPrice {