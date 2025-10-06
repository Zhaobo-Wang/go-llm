package services

import (
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/Zhaobo-Wang/go-project-unregister/database"
	"github.com/Zhaobo-Wang/go-project-unregister/models"
)

// UploadFile 上传文件
func UploadFile(conversationID, userID uint, fileHeader *multipart.FileHeader) (models.FileUploadResponse, error) {
	// 打开文件
	file, err := fileHeader.Open()
	if err != nil {
		return models.FileUploadResponse{}, fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	// 读取文件内容
	fileContent, err := io.ReadAll(file)
	if err != nil {
		return models.FileUploadResponse{}, fmt.Errorf("failed to read file: %v", err)
	}

	// 获取文件信息
	fileName := fileHeader.Filename
	fileSize := fileHeader.Size
	fileExt := strings.ToLower(filepath.Ext(fileName))

	// 验证文件类型
	allowedTypes := map[string]string{
		".txt":  "text/plain",
		".md":   "text/markdown",
		".py":   "text/x-python",
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
	}

	mimeType, exists := allowedTypes[fileExt]
	if !exists {
		return models.FileUploadResponse{}, fmt.Errorf("unsupported file type: %s", fileExt)
	}

	// 生成文件路径（这里简化处理，实际项目中应该存储到文件系统）
	filePath := fmt.Sprintf("uploads/%d_%d_%s", userID, time.Now().Unix(), fileName)

	// 对于文本文件，直接存储内容；对于图片文件，存储base64编码
	var contentToStore string
	if strings.HasPrefix(mimeType, "text/") {
		contentToStore = string(fileContent)
	} else {
		// 图片文件存储为base64
		contentToStore = base64.StdEncoding.EncodeToString(fileContent)
	}

	// 创建文件记录
	fileUpload := models.FileUpload{
		ConversationID: conversationID,
		UserID:         userID,
		FileName:       fileName,
		OriginalName:   fileName,
		FileType:       strings.TrimPrefix(fileExt, "."),
		FileSize:       fileSize,
		FilePath:       filePath,
		FileContent:    contentToStore,
		MimeType:       mimeType,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 保存到数据库
	if err := database.DB.Create(&fileUpload).Error; err != nil {
		return models.FileUploadResponse{}, fmt.Errorf("failed to save file to database: %v", err)
	}

	// 返回响应
	response := models.FileUploadResponse{
		ID:             fileUpload.ID,
		ConversationID: fileUpload.ConversationID,
		FileName:       fileUpload.FileName,
		OriginalName:   fileUpload.OriginalName,
		FileType:       fileUpload.FileType,
		FileSize:       fileUpload.FileSize,
		MimeType:       fileUpload.MimeType,
		CreatedAt:      fileUpload.CreatedAt.Format(time.RFC3339),
	}

	return response, nil
}

// GetFilesByConversation 获取对话的所有文件
func GetFilesByConversation(conversationID, userID uint) ([]models.FileUploadResponse, error) {
	var files []models.FileUpload
	if err := database.DB.Where("conversation_id = ? AND user_id = ?", conversationID, userID).
		Order("created_at DESC").Find(&files).Error; err != nil {
		return nil, fmt.Errorf("failed to get files: %v", err)
	}

	var responses []models.FileUploadResponse
	for _, file := range files {
		responses = append(responses, models.FileUploadResponse{
			ID:             file.ID,
			ConversationID: file.ConversationID,
			FileName:       file.FileName,
			OriginalName:   file.OriginalName,
			FileType:       file.FileType,
			FileSize:       file.FileSize,
			MimeType:       file.MimeType,
			CreatedAt:      file.CreatedAt.Format(time.RFC3339),
		})
	}

	return responses, nil
}

// GetFileContent 获取文件内容
func GetFileContent(fileID, userID uint) (string, error) {
	var file models.FileUpload
	if err := database.DB.Where("id = ? AND user_id = ?", fileID, userID).First(&file).Error; err != nil {
		return "", fmt.Errorf("file not found: %v", err)
	}

	return file.FileContent, nil
}

// DeleteFile 删除文件
func DeleteFile(fileID, userID uint) error {
	result := database.DB.Where("id = ? AND user_id = ?", fileID, userID).Delete(&models.FileUpload{})
	if result.Error != nil {
		return fmt.Errorf("failed to delete file: %v", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("file not found or unauthorized")
	}
	return nil
}
