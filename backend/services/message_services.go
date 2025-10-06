package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/Zhaobo-Wang/go-project-unregister/config"
	"github.com/Zhaobo-Wang/go-project-unregister/models"
)

type LLMRequest struct {
	Model          string           `json:"model"`
	Messages       []models.Message `json:"messages"`
	MaxTokens      int              `json:"max_tokens,omitempty"`
	ThinkingBudget int              `json:"thinking_budget,omitempty"`
	TopP           float64          `json:"top_p,omitempty"`
	EnableThinking bool             `json:"enable_thinking,omitempty"`
	Tools          []interface{}    `json:"tools,omitempty"`
	ToolChoice     *struct {
		Type string `json:"type"`
	} `json:"tool_choice,omitempty"`
}

// For v2 API (chat/completions)
type LLMResponseV2 struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"` // Added this field
		Message struct {
			Role             string `json:"role"`
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content,omitempty"`
			ToolCalls        []struct {
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls,omitempty"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens            int      `json:"prompt_tokens"`
		CompletionTokens        int      `json:"completion_tokens"`
		TotalTokens             int      `json:"total_tokens"`
		CompletionTokensDetails struct { // Added this field
			ReasoningTokens int `json:"reasoning_tokens"`
		} `json:"completion_tokens_details"`
	} `json:"usage"`
	SystemFingerprint string `json:"system_fingerprint"` // Added this field
}

// For v1 API (messages)
type LLMResponseV1 struct {
	Content []struct {
		Text string `json:"text"`
		Type string `json:"type"`
	} `json:"content"`
	ID           string      `json:"id"`
	Model        string      `json:"model"`
	Role         string      `json:"role"`
	StopReason   string      `json:"stop_reason"`
	StopSequence interface{} `json:"stop_sequence"`
	Type         string      `json:"type"`
	Usage        struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

// Unified response type for controller
type LLMResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Content string `json:"content"`
	Role    string `json:"role"`
	Usage   struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
		TotalTokens  int `json:"total_tokens,omitempty"`
	} `json:"usage"`
}

func SendMessageToLLMV1(message models.Message) (LLMResponse, error) {
	llmConfig := config.GetLLMConfig()
	url := llmConfig.APIEndpoint + "/messages"
	payload := LLMRequest{
		Model: llmConfig.GetDefaultModel(),
		Messages: []models.Message{
			message,
		},
		MaxTokens: 8192,
		ToolChoice: &struct {
			Type string `json:"type"`
		}{
			Type: "auto",
		},
	}

	return sendRequestV1(url, payload, llmConfig)
}

func SendMessageToLLMV2(message models.Message, enableThinking bool) (LLMResponse, error) {
	llmConfig := config.GetLLMConfig()
	url := llmConfig.APIEndpoint + "/chat/completions"

	// Choose the appropriate model based on thinking requirement
	var model string
	var actualEnableThinking bool

	if enableThinking {
		model = llmConfig.GetThinkingModel()
		// Only enable thinking if we're using a Pro/ model that supports it
		actualEnableThinking = strings.HasPrefix(model, "Pro/")
		fmt.Printf("Using thinking model: %s, actualEnableThinking: %v\n", model, actualEnableThinking)
	} else {
		model = llmConfig.GetDefaultModel()
		actualEnableThinking = false
		fmt.Printf("Using default model: %s\n", model)
	}

	payload := LLMRequest{
		Model: model,
		Messages: []models.Message{
			message,
		},
		TopP:  0.7,
		Tools: []interface{}{}, // 空数组
	}

	// Only add thinking-related parameters if the model supports them
	if actualEnableThinking {
		payload.ThinkingBudget = 4096
		payload.EnableThinking = true
	}

	// Log the request for debugging
	fmt.Printf("Sending request to %s with model: %s, enableThinking: %v\n", url, model, actualEnableThinking)

	return sendRequestV2(url, payload, llmConfig)
}

func sendRequestV1(url string, payload LLMRequest, llmConfig *config.LLMConfig) (LLMResponse, error) {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return LLMResponse{}, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return LLMResponse{}, err
	}

	req.Header.Set("Authorization", "Bearer "+llmConfig.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return LLMResponse{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return LLMResponse{}, err
	}

	var responseV1 LLMResponseV1
	err = json.Unmarshal(body, &responseV1)
	if err != nil {
		return LLMResponse{}, err
	}

	// Convert to unified response format
	unifiedResponse := LLMResponse{
		ID:    responseV1.ID,
		Model: responseV1.Model,
		Role:  responseV1.Role,
		Usage: struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
			TotalTokens  int `json:"total_tokens,omitempty"`
		}{
			InputTokens:  responseV1.Usage.InputTokens,
			OutputTokens: responseV1.Usage.OutputTokens,
			TotalTokens:  responseV1.Usage.InputTokens + responseV1.Usage.OutputTokens,
		},
	}

	// Concatenate all text content
	if len(responseV1.Content) > 0 {
		unifiedResponse.Content = responseV1.Content[0].Text
		for i := 1; i < len(responseV1.Content); i++ {
			unifiedResponse.Content += responseV1.Content[i].Text
		}
	}

	return unifiedResponse, nil
}

func sendRequestV2(url string, payload LLMRequest, llmConfig *config.LLMConfig) (LLMResponse, error) {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return LLMResponse{}, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return LLMResponse{}, err
	}

	req.Header.Set("Authorization", "Bearer "+llmConfig.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return LLMResponse{}, err
	}
	defer resp.Body.Close()

	// Check HTTP status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return LLMResponse{}, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return LLMResponse{}, err
	}

	// Log the raw response for debugging
	fmt.Printf("Raw API Response: %s\n", string(body))

	var responseV2 LLMResponseV2
	err = json.Unmarshal(body, &responseV2)
	if err != nil {
		return LLMResponse{}, err
	}

	// Convert to unified response format
	unifiedResponse := LLMResponse{
		ID:    responseV2.ID,
		Model: responseV2.Model,
		Usage: struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
			TotalTokens  int `json:"total_tokens,omitempty"`
		}{
			InputTokens:  responseV2.Usage.PromptTokens,
			OutputTokens: responseV2.Usage.CompletionTokens,
			TotalTokens:  responseV2.Usage.TotalTokens,
		},
	}

	// Extract content from the first choice if available
	if len(responseV2.Choices) > 0 {
		choice := responseV2.Choices[0]
		unifiedResponse.Role = choice.Message.Role

		// For thinking models, check if content is in ReasoningContent field
		if payload.EnableThinking && choice.Message.ReasoningContent != "" {
			unifiedResponse.Content = choice.Message.ReasoningContent
		} else {
			unifiedResponse.Content = choice.Message.Content
		}

		// If both are empty, try to get any available content
		if unifiedResponse.Content == "" && choice.Message.ReasoningContent != "" {
			unifiedResponse.Content = choice.Message.ReasoningContent
		}

		// Log content extraction for debugging
		fmt.Printf("Extracted content: '%s', ReasoningContent: '%s', EnableThinking: %v\n",
			choice.Message.Content, choice.Message.ReasoningContent, payload.EnableThinking)
	} else {
		return LLMResponse{}, fmt.Errorf("no choices in API response")
	}

	// Validate that we have content
	if unifiedResponse.Content == "" {
		return LLMResponse{}, fmt.Errorf("empty content in API response")
	}

	return unifiedResponse, nil
}
