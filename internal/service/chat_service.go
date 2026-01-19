package service

import (
	"chat-api/internal/domain"
	"chat-api/internal/repository"
)

type ChatService interface {
	CreateChat(title string) (*domain.Chat, error)
	GetChat(id int, limit int) (*domain.Chat, error)
	DeleteChat(id int) error
}

type chatService struct {
	chatRepo    repository.ChatRepository
	messageRepo repository.MessageRepository
}

func NewChatService(
	chatRepo repository.ChatRepository,
	messageRepo repository.MessageRepository,
) ChatService {
	return &chatService{
		chatRepo:    chatRepo,
		messageRepo: messageRepo,
	}
}

func (s *chatService) CreateChat(title string) (*domain.Chat, error) {
	chat := &domain.Chat{
		Title: title,
	}

	if err := chat.Validate(); err != nil {
		return nil, err
	}

	if err := s.chatRepo.Create(chat); err != nil {
		return nil, err
	}

	return chat, nil
}

func (s *chatService) GetChat(id int, limit int) (*domain.Chat, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	return s.chatRepo.GetByID(id, limit)
}

func (s *chatService) DeleteChat(id int) error {
	return s.chatRepo.Delete(id)
}
