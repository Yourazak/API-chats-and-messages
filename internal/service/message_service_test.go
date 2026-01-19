package service

import (
	"testing"

	"chat-api/internal/domain"
	"chat-api/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestMessageService_CreateMessage_Success(t *testing.T) {
	msgRepo := new(MockMessageRepository)
	chatRepo := new(MockChatRepository)

	service := NewMessageService(msgRepo, chatRepo)
	chatID := 1
	text := "Тестовое сообщение"

	chatRepo.On("Exists", chatID).
		Return(true, nil).
		Once()

	msgRepo.On("Create", mock.AnythingOfType("*domain.Message")).
		Return(nil).
		Once()

	message, err := service.CreateMessage(chatID, text)

	assert.NoError(t, err)
	assert.NotNil(t, message)
	assert.Equal(t, chatID, message.ChatID)
	assert.Equal(t, text, message.Text)
	chatRepo.AssertExpectations(t)
	msgRepo.AssertExpectations(t)
}

func TestMessageService_CreateMessage_ChatNotFound(t *testing.T) {
	msgRepo := new(MockMessageRepository)
	chatRepo := new(MockChatRepository)

	service := NewMessageService(msgRepo, chatRepo)

	chatRepo.On("Exists", 999).
		Return(false, nil).
		Once()

	message, err := service.CreateMessage(999, "Текст")

	assert.Error(t, err)
	assert.Nil(t, message)
	assert.IsType(t, domain.NotFoundError{}, err)
	msgRepo.AssertNotCalled(t, "Create")
}

func TestMessageService_CreateMessage_EmptyText(t *testing.T) {
	msgRepo := new(MockMessageRepository)
	chatRepo := new(MockChatRepository)

	service := NewMessageService(msgRepo, chatRepo)

	chatRepo.On("Exists", 1).
		Return(true, nil).
		Once()

	message, err := service.CreateMessage(1, "   ")

	assert.Error(t, err)
	assert.Nil(t, message)
	assert.IsType(t, domain.ValidationError{}, err)
	msgRepo.AssertNotCalled(t, "Create")
}

func TestMessageService_CreateMessage_TextTooLong(t *testing.T) {
	msgRepo := new(MockMessageRepository)
	chatRepo := new(MockChatRepository)

	service := NewMessageService(msgRepo, chatRepo)
	longText := string(make([]byte, 5001)) // 5001 символ

	chatRepo.On("Exists", 1).
		Return(true, nil).
		Once()

	message, err := service.CreateMessage(1, longText)

	assert.Error(t, err)
	assert.Nil(t, message)
	assert.IsType(t, domain.ValidationError{}, err)
	msgRepo.AssertNotCalled(t, "Create")
}
