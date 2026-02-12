package handlers
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/taarifr5/petites-annonces/middleware"
	"github.com/taarifr5/petites-annonces/models"
	"github.com/taarifr5/petites-annonces/services"
)

type AuthHandler struct {
	service *services.AuthService
}

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

// Register enregistre un nouvel utilisateur
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),























































































}	})		Message: "Déconnexion réussie",	c.JSON(http.StatusOK, models.SuccessResponse{	}		return		})			Message: err.Error(),			Error:   "logout_error",		c.JSON(http.StatusInternalServerError, models.ErrorResponse{	if err := h.service.Logout(userID); err != nil {	userID := middleware.GetUserIDFromContext(c)func (h *AuthHandler) Logout(c *gin.Context) {// Logout déconnecte l'utilisateur}	})		"expires_in":   900,		"access_token": accessToken,	c.JSON(http.StatusOK, gin.H{	}		return		})			Message: err.Error(),			Error:   "refresh_error",		c.JSON(http.StatusUnauthorized, models.ErrorResponse{	if err != nil {	accessToken, err := h.service.RefreshAccessToken(req.RefreshToken)	}		return		})			Message: err.Error(),			Error:   "validation_error",		c.JSON(http.StatusBadRequest, models.ErrorResponse{	if err := c.ShouldBindJSON(&req); err != nil {	}		RefreshToken string `json:"refresh_token" binding:"required"`	var req struct {func (h *AuthHandler) RefreshToken(c *gin.Context) {// RefreshToken génère un nouveau access token}	c.JSON(http.StatusOK, authResp)	}		return		})			Message: err.Error(),			Error:   "login_error",		c.JSON(http.StatusUnauthorized, models.ErrorResponse{	if err != nil {	authResp, err := h.service.Login(req.Email, req.Password)	}		return		})			Message: err.Error(),			Error:   "validation_error",		c.JSON(http.StatusBadRequest, models.ErrorResponse{	if err := c.ShouldBindJSON(&req); err != nil {	var req models.LoginRequestfunc (h *AuthHandler) Login(c *gin.Context) {// Login authentifie un utilisateur}	})		Data:    user,		Message: "Utilisateur créé avec succès",	c.JSON(http.StatusCreated, models.SuccessResponse{	}		return		})			Message: err.Error(),			Error:   "register_error",		c.JSON(http.StatusBadRequest, models.ErrorResponse{	if err != nil {	user, err := h.service.Register(&req)	}		return		})