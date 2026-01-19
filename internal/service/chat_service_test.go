package service

import (
	"testing"

	"chat-api/internal/domain"
	"chat-api/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockChatRepository struct {
	mock.Mock
}

func (m *MockChatRepository) Create(chat *domain.Chat) error {
	args := m.Called(chat)
	return args.Error(0)
}

func (m *MockChatRepository) GetByID(id int, limit int) (*domain.Chat, error) {
	args := m.Called(id, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Chat), args.Error(1)
}

func (m *MockChatRepository) Delete(id int) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockChatRepository) Exists(id int) (bool, error) {
	args := m.Called(id)
	return args.Bool(0), args.Error(1)
}

type MockMessageRepository struct {
	mock.Mock
}

func (m *MockMessageRepository) Create(message *domain.Message) error {
	args := m.Called(message)
	return args.Error(0)
}

func TestChatService_CreateChat_Success(t *testing.T) {
	chatRepo := new(MockChatRepository)
	msgRepo := new(MockMessageRepository)

	service := NewChatService(chatRepo, msgRepo)
	title := "Новый чат"

	chatRepo.On("Create", mock.AnythingOfType("*domain.Chat")).
		Return(nil).
		Once()

	chat, err := service.CreateChat(title)

	assert.NoError(t, err)
	assert.NotNil(t, chat)
	assert.Equal(t, title, chat.Title)
	chatRepo.AssertExpectations(t)
}

func TestChatService_CreateChat_EmptyTitle(t *testing.T) {
	chatRepo := new(MockChatRepository)
	msgRepo := new(MockMessageRepository)

	service := NewChatService(chatRepo, msgRepo)

	chat, err := service.CreateChat("   ") // Пробелы

	assert.Error(t, err)
	assert.Nil(t, chat)
	assert.IsType(t, domain.ValidationError{}, err)
	chatRepo.AssertNotCalled(t, "Create")
}

func TestChatService_CreateChat_TitleTooLong(t *testing.T) {
	chatRepo := new(MockChatRepository)
	msgRepo := new(MockMessageRepository)

	service := NewChatService(chatRepo, msgRepo)
	longTitle := string(make([]byte, 201)) // 201 символ

	chat, err := service.CreateChat(longTitle)

	assert.Error(t, err)
	assert.Nil(t, chat)
	assert.IsType(t, domain.ValidationError{}, err)
	chatRepo.AssertNotCalled(t, "Create")
}

func TestChatService_GetChat_Success(t *testing.T) {
	chatRepo := new(MockChatRepository)
	msgRepo := new(MockMessageRepository)

	service := NewChatService(chatRepo, msgRepo)

	expectedChat := &domain.Chat{
		ID:    1,
		Title: "Тестовый чат",
	}

	chatRepo.On("GetByID", 1, 20).
		Return(expectedChat, nil).
		Once()

	chat, err := service.GetChat(1, 20)

	assert.NoError(t, err)
	assert.Equal(t, expectedChat, chat)
	chatRepo.AssertExpectations(t)
}

func TestChatService_GetChat_NotFound(t *testing.T) {
	chatRepo := new(MockChatRepository)
	msgRepo := new(MockMessageRepository)

	service := NewChatService(chatRepo, msgRepo)

	chatRepo.On("GetByID", 999, 20).
		Return(nil, domain.NewNotFoundError("чат", 999)).
		Once()

	chat, err := service.GetChat(999, 20)

	assert.Error(t, err)
	assert.Nil(t, chat)
	assert.IsType(t, domain.NotFoundError{}, err)
	chatRepo.AssertExpectations(t)
}

func TestChatService_GetChat_AdjustLimit(t *testing.T) {
	chatRepo := new(MockChatRepository)
	msgRepo := new(MockMessageRepository)

	service := NewChatService(chatRepo, msgRepo)

	testCases := []struct {
		name     string
		input    int
		expected int
	}{
		{"Меньше 1", 0, 20},
		{"Равно 1", 1, 1},
		{"Больше 100", 150, 100},
		{"В пределах", 50, 50},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			chatRepo := new(MockChatRepository)
			msgRepo := new(MockMessageRepository)
			service := NewChatService(chatRepo, msgRepo)

			expectedChat := &domain.Chat{ID: 1, Title: "Тест"}

			chatRepo.On("GetByID", 1, tc.expected).
				Return(expectedChat, nil).
				Once()

			chat, err := service.GetChat(1, tc.input)

			assert.NoError(t, err)
			assert.NotNil(t, chat)
			chatRepo.AssertExpectations(t)
		})
	}
}

func TestChatService_DeleteChat_Success(t *testing.T) {
	chatRepo := new(MockChatRepository)
	msgRepo := new(MockMessageRepository)

	service := NewChatService(chatRepo, msgRepo)

	chatRepo.On("Delete", 1).
		Return(nil).
		Once()

	err := service.DeleteChat(1)

	assert.NoError(t, err)
	chatRepo.AssertExpectations(t)
}

func TestChatService_DeleteChat_NotFound(t *testing.T) {
	chatRepo := new(MockChatRepository)
	msgRepo := new(MockMessageRepository)

	service := NewChatService(chatRepo, msgRepo)

	notFoundErr := domain.NewNotFoundError("чат", 999)
	chatRepo.On("Delete", 999).
		Return(notFoundErr).
		Once()

	err := service.DeleteChat(999)
	
	assert.Error(t, err)
	assert.IsType(t, domain.NotFoundError{}, err)
	chatRepo.AssertExpectations(t)
}
