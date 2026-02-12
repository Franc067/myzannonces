package handlers
package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/taarifr5/petites-annonces/models"
	"github.com/taarifr5/petites-annonces/services"
)

type SearchHandler struct {
	service *services.SearchService
}

func NewSearchHandler(service *services.SearchService) *SearchHandler {
	return &SearchHandler{service: service}
}

// Search effectue une recherche
func (h *SearchHandler) Search(c *gin.Context) {
	// Extraire les paramètres de recherche
	minPrice, _ := strconv.ParseFloat(c.DefaultQuery("min_price", "0"), 64)
	maxPrice, _ := strconv.ParseFloat(c.DefaultQuery("max_price", "0"), 64)
	latitude, _ := strconv.ParseFloat(c.DefaultQuery("latitude", "0"), 64)
	longitude, _ := strconv.ParseFloat(c.DefaultQuery("longitude", "0"), 64)
	distance, _ := strconv.Atoi(c.DefaultQuery("distance", "0"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	req := &models.SearchRequest{
		Query:       c.DefaultQuery("q", ""),
		Category:    c.DefaultQuery("category", ""),
		SubCategory: c.DefaultQuery("sub_category", ""),
		Region:      c.DefaultQuery("region", ""),
		City:        c.DefaultQuery("city", ""),
		MinPrice:    minPrice,
		MaxPrice:    maxPrice,
		Latitude:    latitude,
		Longitude:   longitude,
		Distance:    distance,
		SortBy:      c.DefaultQuery("sort_by", "date"),
		Page:        page,
		PageSize:    pageSize,
	}

	result, err := h.service.Search(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "search_error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetSavedSearches récupère les recherches sauvegardées
func (h *SearchHandler) GetSavedSearches(c *gin.Context) {
	userID := c.GetString("user_id")

	searches, err := h.service.GetSavedSearches(userID)
	if err != nil {






























































}	})		Message: "Recherche supprimée",	c.JSON(http.StatusOK, models.SuccessResponse{	}		return		})			Message: err.Error(),			Error:   "delete_error",		c.JSON(http.StatusInternalServerError, models.ErrorResponse{	if err := h.service.DeleteSavedSearch(userID, searchID); err != nil {	searchID := c.Param("id")	userID := c.GetString("user_id")func (h *SearchHandler) DeleteSavedSearch(c *gin.Context) {// DeleteSavedSearch supprime une recherche sauvegardée}	c.JSON(http.StatusCreated, savedSearch)	}		return		})			Message: err.Error(),			Error:   "create_error",		c.JSON(http.StatusInternalServerError, models.ErrorResponse{	if err != nil {	)		req.NotifyNew,		models.JSONMap(req.Query),		req.Name,		userID,	savedSearch, err := h.service.CreateSavedSearch(	}		return		})			Message: err.Error(),			Error:   "validation_error",		c.JSON(http.StatusBadRequest, models.ErrorResponse{	if err := c.ShouldBindJSON(&req); err != nil {	}		NotifyNew bool              `json:"notify_new"`		Query     map[string]interface{} `json:"query" binding:"required"`		Name      string            `json:"name" binding:"required"`	var req struct {	userID := c.GetString("user_id")func (h *SearchHandler) CreateSavedSearch(c *gin.Context) {// CreateSavedSearch crée une recherche sauvegardée}	c.JSON(http.StatusOK, searches)	}		return		})			Message: err.Error(),			Error:   "list_error",		c.JSON(http.StatusInternalServerError, models.ErrorResponse{