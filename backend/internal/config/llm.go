package config

import (
	"errors"
	"strings"
)

const (
	LLMProviderOpenAI  = "openai"
	LLMProviderBedrock = "bedrock"
	LLMProviderMock    = "mock"
)

type LLMConfig struct {
	Provider         string `env:"LLM_PROVIDER" envDefault:"openai"`
	PromptsDirectory string `env:"PROMPTS_DIR" envDefault:"./prompts"`
}

func (c *LLMConfig) normalize() {
	c.Provider = strings.ToLower(strings.TrimSpace(c.Provider))
	c.PromptsDirectory = strings.TrimSpace(c.PromptsDirectory)
}

func (c LLMConfig) Validate() error {
	switch c.Provider {
	case LLMProviderOpenAI, LLMProviderBedrock, LLMProviderMock:
	default:
		return errors.New("LLM_PROVIDER must be openai, bedrock or mock")
	}
	if c.PromptsDirectory == "" {
		return errors.New("PROMPTS_DIR must not be blank")
	}
	return nil
}

type OpenAIConfig struct {
	APIKey          string `env:"OPENAI_API_KEY"`
	Model           string `env:"OPENAI_MODEL"`
	MaxOutputTokens int    `env:"OPENAI_MAX_OUTPUT_TOKENS" envDefault:"12000"`
	MaxRetries      int    `env:"OPENAI_MAX_RETRIES" envDefault:"0"`
}

func (c *OpenAIConfig) normalize() {
	c.APIKey = strings.TrimSpace(c.APIKey)
	c.Model = strings.TrimSpace(c.Model)
}

func (c OpenAIConfig) Validate() error {
	if c.APIKey == "" || c.Model == "" {
		return errors.New("OPENAI_API_KEY and OPENAI_MODEL must not be blank")
	}
	if c.MaxOutputTokens < 256 || c.MaxOutputTokens > 100000 {
		return errors.New("OPENAI_MAX_OUTPUT_TOKENS must be between 256 and 100000")
	}
	if c.MaxRetries < 0 || c.MaxRetries > 1 {
		return errors.New("OPENAI_MAX_RETRIES must be 0 or 1")
	}
	return nil
}

type BedrockConfig struct {
	Region          string `env:"BEDROCK_REGION"`
	ModelID         string `env:"BEDROCK_MODEL_ID"`
	MaxOutputTokens int32  `env:"BEDROCK_MAX_OUTPUT_TOKENS" envDefault:"12000"`
}

func (c *BedrockConfig) normalize() {
	c.Region = strings.TrimSpace(c.Region)
	c.ModelID = strings.TrimSpace(c.ModelID)
}

func (c BedrockConfig) Validate() error {
	if c.ModelID == "" {
		return errors.New("BEDROCK_MODEL_ID must not be blank")
	}
	if c.MaxOutputTokens <= 0 {
		return errors.New("BEDROCK_MAX_OUTPUT_TOKENS must be positive")
	}
	return nil
}
