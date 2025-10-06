package services

import (
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/Zhaobo-Wang/go-project-unregister/database"
	"github.com/Zhaobo-Wang/go-project-unregister/models"
)

// UploadTodoFile 上传文件到todo
func UploadTodoFile(todoID uint, userID uint, fileHeader *multipart.FileHeader) (*models.TodoFile, error) {
	// 验证文件类型
	allowedTypes := map[string]bool{
		".txt":  true,
		".md":   true,
		".py":   true,
		".png":  true,
		".jpg":  true,
		".jpeg": true,
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if !allowedTypes[ext] {
		return nil, fmt.Errorf("file type %s not allowed. Only .txt, .md, .py, .png, .jpg files are supported", ext)
	}

	// 验证文件大小 (最大10MB)
	if fileHeader.Size > 10*1024*1024 {
		return nil, fmt.Errorf("file size too large. Maximum size is 10MB")
	}

	// 打开文件
	file, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	// 读取文件内容
	fileContent, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %v", err)
	}

	// 生成文件名
	fileName := fmt.Sprintf("todo_%d_%d_%s", todoID, userID, fileHeader.Filename)

	// 确定MIME类型
	mimeType := getMimeType(ext)

	// 创建文件记录
	todoFile := &models.TodoFile{
		TodoID:       todoID,
		UserID:       userID,
		FileName:     fileName,
		OriginalName: fileHeader.Filename,
		FileType:     strings.TrimPrefix(ext, "."),
		FileSize:     fileHeader.Size,
		FilePath:     fmt.Sprintf("/uploads/todos/%s", fileName),
		FileContent:  base64.StdEncoding.EncodeToString(fileContent),
		MimeType:     mimeType,
	}

	// 保存到数据库
	if err := database.DB.Create(todoFile).Error; err != nil {
		return nil, fmt.Errorf("failed to save file to database: %v", err)
	}

	return todoFile, nil
}

// GetTodoFiles 获取todo的文件列表
func GetTodoFiles(todoID uint, userID uint) ([]models.TodoFile, error) {
	var files []models.TodoFile
	if err := database.DB.Where("todo_id = ? AND user_id = ?", todoID, userID).Find(&files).Error; err != nil {
		return nil, fmt.Errorf("failed to get files: %v", err)
	}
	return files, nil
}

// GetTodoFileContent 获取文件内容
func GetTodoFileContent(fileID uint, userID uint) (string, error) {
	var file models.TodoFile
	if err := database.DB.Where("id = ? AND user_id = ?", fileID, userID).First(&file).Error; err != nil {
		return "", fmt.Errorf("file not found: %v", err)
	}

	// 解码base64内容
	content, err := base64.StdEncoding.DecodeString(file.FileContent)
	if err != nil {
		return "", fmt.Errorf("failed to decode file content: %v", err)
	}

	return string(content), nil
}

// DeleteTodoFile 删除文件
func DeleteTodoFile(fileID uint, userID uint) error {
	var file models.TodoFile
	if err := database.DB.Where("id = ? AND user_id = ?", fileID, userID).First(&file).Error; err != nil {
		return fmt.Errorf("file not found: %v", err)
	}

	if err := database.DB.Delete(&file).Error; err != nil {
		return fmt.Errorf("failed to delete file: %v", err)
	}

	return nil
}

// getMimeType 根据文件扩展名获取MIME类型
func getMimeType(ext string) string {
	mimeTypes := map[string]string{
		".txt":  "text/plain",
		".md":   "text/markdown",
		".py":   "text/x-python",
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
	}

	if mimeType, exists := mimeTypes[ext]; exists {
		return mimeType
	}
	return "application/octet-stream"
}
