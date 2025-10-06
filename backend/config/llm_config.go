package config

import (
	"fmt"
	"os"
	"strings"
)

// LLMConfig holds the configuration for LLM API
type LLMConfig struct {
	APIEndpoint string
	APIKey      string
	Models      []string
}

// GetLLMConfig returns the LLM configuration from environment variables
func GetLLMConfig() *LLMConfig {
	config := &LLMConfig{
		APIEndpoint: getEnvOrDefault("LLM_API_ENDPOINT", "https://api.siliconflow.cn/v1"),
		APIKey:      getEnvOrDefault("LLM_API_KEY", "sk-xvcdofkkvlndxowhiwdptngunifwxxvclccffxsapquawiur"),
		Models:      parseModels(getEnvOrDefault("LLM_MODELS", "deepseek-ai/DeepSeek-V3.1")),
	}
	return config
}

// getEnvOrDefault gets an environment variable or returns a default value
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// parseModels parses comma-separated model names into a slice
func parseModels(modelsStr string) []string {
	if modelsStr == "" {
		return []string{}
	}

	models := strings.Split(modelsStr, ",")
	for i, model := range models {
		models[i] = strings.TrimSpace(model)
	}
	return models
}

// GetDefaultModel returns the first model from the configured models
func (c *LLMConfig) GetDefaultModel() string {
	if len(c.Models) > 0 {
		return c.Models[0]
	}
	return "deepseek-ai/DeepSeek-V3.1" // fallback
}

// GetThinkingModel returns a model that supports thinking (Pro/ prefix)
func (c *LLMConfig) GetThinkingModel() string {
	fmt.Printf("Available models: %v\n", c.Models)
	for _, model := range c.Models {
		if strings.HasPrefix(model, "Pro/") {
			fmt.Printf("Found thinking model: %s\n", model)
			return model
		}
	}
	// If no Pro/ model found, return the default model
	fmt.Printf("No thinking model found, using default: %s\n", c.GetDefaultModel())
	return c.GetDefaultModel()
}
