package models

import (
	"time"

	"gorm.io/gorm"
)

// Conversation 对话会话模型
type Conversation struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Title     string         `json:"title" gorm:"size:255;not null"`
	UserID    uint           `json:"user_id" gorm:"not null;index"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// ConversationMessage 对话消息模型
type ConversationMessage struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	ConversationID uint           `json:"conversation_id" gorm:"not null;index"`
	Role           string         `json:"role" gorm:"size:50;not null"`
	Content        string         `json:"content" gorm:"type:text;not null"`
	Model          string         `json:"model" gorm:"size:100"`
	EnableThinking bool           `json:"enable_thinking" gorm:"default:false"`
	TokenUsage     string         `json:"token_usage" gorm:"type:json"`
	CreatedAt      time.Time      `json:"created_at"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// ConversationWithMessages 包含消息的对话模型
type ConversationWithMessages struct {
	Conversation
	Messages []ConversationMessage `json:"messages"`
}
