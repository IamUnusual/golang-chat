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

type ChatHandler struct {
	chatService *services.ChatService
}

func NewChatHandler(db *gorm.DB) *ChatHandler {
	return &ChatHandler{
		chatService: services.NewChatService(db),
	}
}

func (h *ChatHandler) CreateConversation(c *gin.Context) {
	var req models.ConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request"))
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Unauthorized"))
		return
	}

	conversation, err := h.chatService.CreateConversation(userID.(uint), req.Title)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Failed to create conversation"))
		return
	}

	response := models.ConversationResponse{
		ID:        conversation.ID,
		UserID:    conversation.UserID,
		Title:     conversation.Title,
		CreatedAt: conversation.CreatedAt,
	}

	c.JSON(http.StatusCreated, utils.SuccessResponse(response))
}

func (h *ChatHandler) GetConversations(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Unauthorized"))
		return
	}

	conversations, err := h.chatService.GetConversations(userID.(uint))
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Failed to get conversations"))
		return
	}

	var responses []models.ConversationResponse
	for _, conv := range conversations {
		responses = append(responses, models.ConversationResponse{
			ID:        conv.ID,
			UserID:    conv.UserID,
			Title:     conv.Title,
			CreatedAt: conv.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, utils.SuccessResponse(responses))
}

func (h *ChatHandler) GetConversation(c *gin.Context) {
	conversationID := c.Param("conversation_id")
	id, err := strconv.ParseUint(conversationID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid conversation ID"))
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Unauthorized"))
		return
	}

	conversation, err := h.chatService.GetConversation(uint(id), userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, utils.ErrorResponse("Conversation not found"))
		return
	}

	var messageResponses []models.MessageResponse
	for _, msg := range conversation.Messages {
		messageResponses = append(messageResponses, models.MessageResponse{
			ID:             msg.ID,
			ConversationID: msg.ConversationID,
			UserID:         msg.UserID,
			Content:        msg.Content,
			Role:           msg.Role,
			CreatedAt:      msg.CreatedAt,
		})
	}

	response := models.ConversationResponse{
		ID:        conversation.ID,
		UserID:    conversation.UserID,
		Title:     conversation.Title,
		CreatedAt: conversation.CreatedAt,
		Messages:  messageResponses,
	}

	c.JSON(http.StatusOK, utils.SuccessResponse(response))
}

func (h *ChatHandler) DeleteConversation(c *gin.Context) {
	conversationID := c.Param("conversation_id")
	id, err := strconv.ParseUint(conversationID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid conversation ID"))
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Unauthorized"))
		return
	}

	if err := h.chatService.DeleteConversation(uint(id), userID.(uint)); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Failed to delete conversation"))
		return
	}

	c.JSON(http.StatusOK, utils.SuccessResponse(map[string]string{"message": "Conversation deleted successfully"}))
}
