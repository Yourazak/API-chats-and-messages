package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChat_Validate_Success(t *testing.T) {
	chat := &Chat{
		Title: "  Валидный чат  ",
	}

	err := chat.Validate()

	assert.NoError(t, err)
	assert.Equal(t, "Валидный чат", chat.Title)
}

func TestChat_Validate_EmptyTitle(t *testing.T) {
	chat := &Chat{
		Title: "   ",
	}

	err := chat.Validate()

	assert.Error(t, err)
	assert.IsType(t, ValidationError{}, err)
}

func TestChat_Validate_TitleTooLong(t *testing.T) {
	longTitle := string(make([]byte, 201))
	chat := &Chat{
		Title: longTitle,
	}

	err := chat.Validate()

	assert.Error(t, err)
	assert.IsType(t, ValidationError{}, err)
}
