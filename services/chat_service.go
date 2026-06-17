package services

import (
	"github.com/IamUnusual/golang-chat/models"
	"github.com/jinzhu/gorm"
)

type ChatService struct {
	db *gorm.DB
}

func NewChatService(db *gorm.DB) *ChatService {
	return &ChatService{db: db}
}

func (s *ChatService) CreateConversation(userID uint, title string) (*models.Conversation, error) {
	conversation := &models.Conversation{
		UserID: userID,
		Title:  title,
	}

	if err := s.db.Create(conversation).Error; err != nil {
		return nil, err
	}

	return conversation, nil
}

func (s *ChatService) GetConversations(userID uint) ([]models.Conversation, error) {
	var conversations []models.Conversation
	if err := s.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&conversations).Error; err != nil {
		return nil, err
	}
	return conversations, nil
}

func (s *ChatService) GetConversation(id, userID uint) (*models.Conversation, error) {
	var conversation models.Conversation
	if err := s.db.Preload("Messages").Where("id = ? AND user_id = ?", id, userID).First(&conversation).Error; err != nil {
		return nil, err
	}
	return &conversation, nil
}

func (s *ChatService) DeleteConversation(id, userID uint) error {
	result := s.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Conversation{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
