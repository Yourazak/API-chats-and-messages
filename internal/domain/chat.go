package domain

import (
	"strings"
	"time"
)

type Chat struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Title     string    `json:"title" gorm:"size:200;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	Messages  []Message `json:"messages,omitempty" gorm:"foreignKey:ChatID;references:ID;constraint:OnDelete:CASCADE"`
}

func (c *Chat) Validate() error {
	c.Title = strings.TrimSpace(c.Title)

	if c.Title == "" {
		return NewValidationError("title", "не может быть пустым")
	}

	if len(c.Title) > 200 {
		return NewValidationError("title", "не может быть длиннее 200 символов")
	}

	return nil
}
