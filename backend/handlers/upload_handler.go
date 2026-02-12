package handlers
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/taarifr5/petites-annonces/middleware"
	"github.com/taarifr5/petites-annonces/models"
	"github.com/taarifr5/petites-annonces/services"
)

type UploadHandler struct {
	service *services.UploadService
}

func NewUploadHandler(service *services.UploadService) *UploadHandler {
	return &UploadHandler{service: service}
}

// UploadPhotos upload les photos d'une annonce
func (h *UploadHandler) UploadPhotos(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)
	announceID := c.Param("id")

	if announceID == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "validation_error",
			Message: "ID annonce requis",
		})
		return
	}

	// Récupérer les fichiers uploads (max 5 fichiers)
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "upload_error",
			Message: "Erreur lecture fichiers",
		})
		return
	}

	files := form.File["photos"]
	if len(files) > 5 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "validation_error",
			Message: "Maximum 5 photos autorisées",
		})
		return
	}

	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "validation_error",
			Message: "Au moins 1 photo requise",
		})
		return
	}

	var photoURLs []string
	for _, file := range files {
		photoURL, err := h.service.UploadPhoto(file)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "upload_error",
				Message: err.Error(),
			})
			return
		}
		photoURLs = append(photoURLs, photoURL)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Photos uploadées",
		"photo_urls":  photoURLs,
		"announce_id": announceID,
	})
}
