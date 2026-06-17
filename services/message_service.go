package services

import (
	"github.com/IamUnusual/golang-chat/models"
	"github.com/jinzhu/gorm"
)

type MessageService struct {
	db *gorm.DB
}

func NewMessageService(db *gorm.DB) *MessageService {
	return &MessageService{db: db}
}

func (s *MessageService) CreateMessage(conversationID, userID uint, content, role string) (*models.Message, error) {
	message := &models.Message{
		ConversationID: conversationID,
		UserID:         userID,
		Content:        content,
		Role:           role,
	}

	if err := s.db.Create(message).Error; err != nil {
		return nil, err
	}

	return message, nil
}

func (s *MessageService) GetMessagesByConversation(conversationID uint) ([]models.Message, error) {
	var messages []models.Message
	if err := s.db.Where("conversation_id = ?", conversationID).Order("created_at ASC").Find(&messages).Error; err != nil {
		return nil, err
	}
	return messages, nil
}

func (s *MessageService) GetMessageByID(id uint) (*models.Message, error) {
	var message models.Message
	if err := s.db.First(&message, id).Error; err != nil {
		return nil, err
	}
	return &message, nil
}
