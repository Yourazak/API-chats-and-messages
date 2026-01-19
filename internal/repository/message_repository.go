package repository

import (
	"chat-api/internal/domain"

	"gorm.io/gorm"
)

type MessageRepository interface {
	Create(message *domain.Message) error
}

type messageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) MessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) Create(message *domain.Message) error {
	var chatExists bool
	err := r.db.Model(&domain.Chat{}).
		Select("count(*) > 0").
		Where("id = ?", message.ChatID).
		Find(&chatExists).Error

	if err != nil {
		return err
	}

	if !chatExists {
		return domain.NewNotFoundError("чат", message.ChatID)
	}

	result := r.db.Create(message)
	return result.Error
}
