package handlers

import (
	"github.com/IamUnusual/golang-chat/models"
	"github.com/IamUnusual/golang-chat/services"
	"github.com/IamUnusual/golang-chat/utils"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	"net/http"
	"strconv"
)

type MessageHandler struct {
	messageService *services.MessageService
}

func NewMessageHandler(db *gorm.DB) *MessageHandler {
	return &MessageHandler{
		messageService: services.NewMessageService(db),
	}
}

func (h *MessageHandler) SendMessage(c *gin.Context) {
	var req models.MessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request"))
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Unauthorized"))
		return
	}

	message, err := h.messageService.CreateMessage(req.ConversationID, userID.(uint), req.Content, req.Role)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Failed to send message"))
		return
	}

	response := models.MessageResponse{
		ID:             message.ID,
		ConversationID: message.ConversationID,
		UserID:         message.UserID,
		Content:        message.Content,
		Role:           message.Role,
		CreatedAt:      message.CreatedAt,
	}

	c.JSON(http.StatusCreated, utils.SuccessResponse(response))
}

func (h *MessageHandler) GetMessages(c *gin.Context) {
	conversationID := c.Param("conversation_id")
	id, err := strconv.ParseUint(conversationID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid conversation ID"))
		return
	}

	messages, err := h.messageService.GetMessagesByConversation(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Failed to get messages"))
		return
	}

	var responses []models.MessageResponse
	for _, msg := range messages {
		responses = append(responses, models.MessageResponse{
			ID:             msg.ID,
			ConversationID: msg.ConversationID,
			UserID:         msg.UserID,
			Content:        msg.Content,
			Role:           msg.Role,
			CreatedAt:      msg.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, utils.SuccessResponse(responses))
}
