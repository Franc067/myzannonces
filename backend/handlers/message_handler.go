package handlers
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/taarifr5/petites-annonces/middleware"
	"github.com/taarifr5/petites-annonces/models"
	"github.com/taarifr5/petites-annonces/services"
)

type MessageHandler struct {
	service *services.AuthService
}

func NewMessageHandler(service *services.AuthService) *MessageHandler {
	return &MessageHandler{service: service}
}

// GetMessages récupère les messages
func (h *MessageHandler) GetMessages(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	// TODO: Implémenter la logique de récupération des messages
	c.JSON(http.StatusOK, gin.H{
		"message":  "Messages de " + userID,
		"messages": []string{},
	})
}

// SendMessage envoie un message
func (h *MessageHandler) SendMessage(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)
	receiverID := c.Param("user_id")

	var req struct {
		Content    string `json:"content" binding:"required"`
		AnnounceID string `json:"announce_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	// TODO: Implémenter l'envoi de message
	c.JSON(http.StatusCreated, gin.H{
		"message": "Message envoyé",
		"from":    userID,
		"to":      receiverID,
	})
}

// MarkAsRead marque un message comme lu
func (h *MessageHandler) MarkAsRead(c *gin.Context) {
	messageID := c.Param("id")

	// TODO: Implémenter la logique de marquage
	c.JSON(http.StatusOK, gin.H{
		"message": "Message marqué comme lu",
		"id":      messageID,
	})
}
