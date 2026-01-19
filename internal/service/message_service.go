package service

import (
	"chat-api/internal/domain"
	"chat-api/internal/repository"
)

type MessageService interface {
	CreateMessage(chatID int, text string) (*domain.Message, error)
}

type messageService struct {
	messageRepo repository.MessageRepository
	chatRepo    repository.ChatRepository
}

func NewMessageService(
	messageRepo repository.MessageRepository,
	chatRepo repository.ChatRepository,
) MessageService {
	return &messageService{
		messageRepo: messageRepo,
		chatRepo:    chatRepo,
	}
}

func (s *messageService) CreateMessage(chatID int, text string) (*domain.Message, error) {
	message := &domain.Message{
		ChatID: chatID,
		Text:   text,
	}

	if err := message.Validate(); err != nil {
		return nil, err
	}

	exists, err := s.chatRepo.Exists(chatID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.NewNotFoundError("чат", chatID)
	}

	if err := s.messageRepo.Create(message); err != nil {
		return nil, err
	}

	return message, nil
}
