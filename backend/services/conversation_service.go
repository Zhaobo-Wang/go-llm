package services

import (
	"encoding/json"
	"fmt"

	"github.com/Zhaobo-Wang/go-project-unregister/database"
	"github.com/Zhaobo-Wang/go-project-unregister/models"
)

// CreateConversation 创建新对话
func CreateConversation(userID uint, title string) (*models.Conversation, error) {
	conversation := &models.Conversation{
		Title:  title,
		UserID: userID,
	}

	result := database.DB.Create(conversation)
	if result.Error != nil {
		return nil, result.Error
	}

	return conversation, nil
}

// GetConversationsByUserID 获取用户的所有对话
func GetConversationsByUserID(userID uint) ([]models.Conversation, error) {
	var conversations []models.Conversation

	result := database.DB.Where("user_id = ?", userID).
		Order("updated_at DESC").
		Find(&conversations)

	if result.Error != nil {
		return nil, result.Error
	}

	return conversations, nil
}

// GetConversationWithMessages 获取对话及其所有消息
func GetConversationWithMessages(conversationID uint, userID uint) (*models.ConversationWithMessages, error) {
	var conversation models.Conversation

	// 获取对话信息
	result := database.DB.Where("id = ? AND user_id = ?", conversationID, userID).
		First(&conversation)
	if result.Error != nil {
		return nil, fmt.Errorf("conversation not found")
	}

	// 获取消息
	var messages []models.ConversationMessage
	result = database.DB.Where("conversation_id = ?", conversationID).
		Order("created_at ASC").
		Find(&messages)
	if result.Error != nil {
		return nil, result.Error
	}

	return &models.ConversationWithMessages{
		Conversation: conversation,
		Messages:     messages,
	}, nil
}

// AddMessageToConversation 向对话添加消息
func AddMessageToConversation(conversationID uint, role, content, model string,
	enableThinking bool, tokenUsage map[string]int) error {

	// 序列化token使用情况
	tokenUsageJSON, err := json.Marshal(tokenUsage)
	if err != nil {
		return err
	}

	message := &models.ConversationMessage{
		ConversationID: conversationID,
		Role:           role,
		Content:        content,
		Model:          model,
		EnableThinking: enableThinking,
		TokenUsage:     string(tokenUsageJSON),
	}

	result := database.DB.Create(message)
	if result.Error != nil {
		return result.Error
	}

	// 更新对话的更新时间
	database.DB.Model(&models.Conversation{}).
		Where("id = ?", conversationID).
		Update("updated_at", database.DB.NowFunc())

	return nil
}

// DeleteConversation 删除对话及其所有消息
func DeleteConversation(conversationID uint, userID uint) error {
	// 使用软删除
	result := database.DB.Where("id = ? AND user_id = ?", conversationID, userID).
		Delete(&models.Conversation{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("conversation not found or access denied")
	}

	return nil
}

// UpdateConversationTitle 更新对话标题
func UpdateConversationTitle(conversationID uint, userID uint, title string) error {
	result := database.DB.Model(&models.Conversation{}).
		Where("id = ? AND user_id = ?", conversationID, userID).
		Updates(map[string]interface{}{
			"title":      title,
			"updated_at": database.DB.NowFunc(),
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("conversation not found or access denied")
	}

	return nil
}
