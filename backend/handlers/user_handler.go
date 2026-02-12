package handlers
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/taarifr5/petites-annonces/middleware"
	"github.com/taarifr5/petites-annonces/models"
	"github.com/taarifr5/petites-annonces/services"
)

type UserHandler struct {
	service *services.AuthService
}

func NewUserHandler(service *services.AuthService) *UserHandler {
	return &UserHandler{service: service}
}

// GetProfile récupère le profil de l'utilisateur
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	user, err := h.service.GetUser(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "not_found",
			Message: "Utilisateur non trouvé",
		})
		return
	}

	c.JSON(http.StatusOK, user)
}

// UpdateProfile met à jour le profil de l'utilisateur
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	var updates models.User
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),















}	c.JSON(http.StatusOK, user)	}		return		})			Message: err.Error(),			Error:   "update_error",		c.JSON(http.StatusInternalServerError, models.ErrorResponse{	if err != nil {	user, err := h.service.UpdateUser(userID, &updates)	}		return		})