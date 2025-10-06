package models

import (
	"gorm.io/gorm"
)

type Todo struct {
	gorm.Model
	ID          uint       `json:"id" gorm:"primaryKey"`
	UserID      uint       `json:"user_id" gorm:"not null"`
	User        User       `json:"-" gorm:"foreignKey:UserID"`
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	Completed   bool       `json:"completed" gorm:"default:false"`
	Files       []TodoFile `json:"files" gorm:"foreignKey:TodoID"`
}

// TodoFile 文件附件模型
type TodoFile struct {
	gorm.Model
	ID           uint   `json:"id" gorm:"primaryKey"`
	TodoID       uint   `json:"todo_id" gorm:"not null"`
	UserID       uint   `json:"user_id" gorm:"not null"`
	FileName     string `json:"file_name" gorm:"type:varchar(255);not null"`
	OriginalName string `json:"original_name" gorm:"type:varchar(255);not null"`
	FileType     string `json:"file_type" gorm:"type:varchar(50);not null"` // txt, md, py, png, jpg
	FileSize     int64  `json:"file_size" gorm:"not null"`
	FilePath     string `json:"file_path" gorm:"type:varchar(500);not null"`
	FileContent  string `json:"file_content" gorm:"type:longtext"` // 存储文件内容
	MimeType     string `json:"mime_type" gorm:"type:varchar(100)"`
}
