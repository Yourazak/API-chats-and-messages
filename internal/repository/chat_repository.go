package repository

import (
	"chat-api/internal/domain"

	"gorm.io/gorm"
)

type ChatRepository interface {
	Create(chat *domain.Chat) error
	GetByID(id int, limit int) (*domain.Chat, error)
	Delete(id int) error
	Exists(id int) (bool, error)
}

type chatRepository struct {
	db *gorm.DB
}

func NewChatRepository(db *gorm.DB) ChatRepository {
	return &chatRepository{db: db}
}

func (r *chatRepository) Create(chat *domain.Chat) error {
	result := r.db.Create(chat)
	return result.Error
}

func (r *chatRepository) GetByID(id int, limit int) (*domain.Chat, error) {
	var chat domain.Chat

	err := r.db.Preload("Messages", func(db *gorm.DB) *gorm.DB {
		return db.Order("messages.created_at DESC").Limit(limit)
	}).First(&chat, id).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.NewNotFoundError("чат", id)
		}
		return nil, err
	}

	return &chat, nil
}

func (r *chatRepository) Delete(id int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var exists bool
		err := tx.Model(&domain.Chat{}).
			Select("count(*) > 0").
			Where("id = ?", id).
			Find(&exists).Error

		if err != nil {
			return err
		}

		if !exists {
			return domain.NewNotFoundError("чат", id)
		}

		return tx.Delete(&domain.Chat{}, id).Error
	})
}

func (r *chatRepository) Exists(id int) (bool, error) {
	var count int64
	err := r.db.Model(&domain.Chat{}).
		Where("id = ?", id).
		Count(&count).Error

	return count > 0, err
}
