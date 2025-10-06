package controllers

import (
	"net/http"
	"strconv"

	"github.com/Zhaobo-Wang/go-project-unregister/models"
	"github.com/Zhaobo-Wang/go-project-unregister/services"
	"github.com/gin-gonic/gin"
)

func SendMessage(c *gin.Context) {
	var message models.Message
	if err := c.ShouldBindJSON(&message); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	apiVersion := c.Query("api_version")
	enableThinking := c.Query("enable_thinking") == "true"
	conversationIDStr := c.Query("conversation_id")

	var response services.LLMResponse
	var err error

	switch apiVersion {
	case "v1":
		response, err = services.SendMessageToLLMV1(message)
	default:
		response, err = services.SendMessageToLLMV2(message, enableThinking)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 如果提供了conversation_id，保存消息到数据库
	if conversationIDStr != "" {
		conversationID, err := strconv.ParseUint(conversationIDStr, 10, 32)
		if err == nil {
			// 保存用户消息
			userTokenUsage := map[string]int{
				"input_tokens":  0,
				"output_tokens": 0,
				"total_tokens":  0,
			}
			services.AddMessageToConversation(uint(conversationID), message.Role, message.Content,
				"user", enableThinking, userTokenUsage)

			// 保存AI响应
			aiTokenUsage := map[string]int{
				"input_tokens":  response.Usage.InputTokens,
				"output_tokens": response.Usage.OutputTokens,
				"total_tokens":  response.Usage.TotalTokens,
			}
			services.AddMessageToConversation(uint(conversationID), response.Role, response.Content,
				response.Model, enableThinking, aiTokenUsage)
		}
	}

	c.JSON(http.StatusOK, response)
}
