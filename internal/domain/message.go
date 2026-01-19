package domain

import (
	"strings"
	"time"
)

type Message struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	ChatID    int       `json:"chat_id" gorm:"not null;index"`
	Text      string    `json:"text" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	Chat      *Chat     `json:"-" gorm:"foreignKey:ChatID;references:ID"`
}

func (m *Message) Validate() error {
	m.Text = strings.TrimSpace(m.Text)

	if m.Text == "" {
		return NewValidationError("text", "не может быть пустым")
	}

	if len(m.Text) > 5000 {
		return NewValidationError("text", "не может быть длиннее 5000 символов")
	}

	return nil
}
