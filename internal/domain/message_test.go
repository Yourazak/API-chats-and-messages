package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMessage_Validate_Success(t *testing.T) {
	message := &Message{
		Text: "  Валидное сообщение  ",
	}

	err := message.Validate()

	assert.NoError(t, err)
	assert.Equal(t, "Валидное сообщение", message.Text)
}

func TestMessage_Validate_EmptyText(t *testing.T) {
	message := &Message{
		Text: "   ",
	}

	err := message.Validate()

	assert.Error(t, err)
	assert.IsType(t, ValidationError{}, err)
}

func TestMessage_Validate_TextTooLong(t *testing.T) {
	longText := string(make([]byte, 5001))
	message := &Message{
		Text: longText,
	}

	err := message.Validate()

	assert.Error(t, err)
	assert.IsType(t, ValidationError{}, err)
}
