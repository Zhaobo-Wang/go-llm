package models

import (
	"time"

	"gorm.io/gorm"
)

// FileUpload 文件上传模型
type FileUpload struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	ConversationID uint           `json:"conversation_id" gorm:"not null"`
	UserID         uint           `json:"user_id" gorm:"not null"`
	FileName       string         `json:"file_name" gorm:"type:varchar(255);not null"`
	OriginalName   string         `json:"original_name" gorm:"type:varchar(255);not null"`
	FileType       string         `json:"file_type" gorm:"type:varchar(50);not null"` // txt, md, py, png, jpg
	FileSize       int64          `json:"file_size" gorm:"not null"`
	FilePath       string         `json:"file_path" gorm:"type:varchar(500);not null"`
	FileContent    string         `json:"file_content" gorm:"type:longtext"` // 存储文件内容
	MimeType       string         `json:"mime_type" gorm:"type:varchar(100)"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at" gorm:"index"` // 软删除
}

// FileUploadRequest 文件上传请求结构
type FileUploadRequest struct {
	ConversationID uint   `json:"conversation_id" binding:"required"`
	FileName       string `json:"file_name"`
	FileType       string `json:"file_type"`
	FileContent    string `json:"file_content"`
}

// FileUploadResponse 文件上传响应结构
type FileUploadResponse struct {
	ID             uint   `json:"id"`
	ConversationID uint   `json:"conversation_id"`
	FileName       string `json:"file_name"`
	OriginalName   string `json:"original_name"`
	FileType       string `json:"file_type"`
	FileSize       int64  `json:"file_size"`
	MimeType       string `json:"mime_type"`
	CreatedAt      string `json:"created_at"`
}
