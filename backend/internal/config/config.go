package config

import (
	"fmt"
	"os"
)

type Config struct {
	OpenAIAPIKey   string
	OpenAIModel    string
	OpenAIBaseURL  string
	RedisURL       string
}

func LoadConfig() (*Config, error) {
	cfg := &Config{
		OpenAIAPIKey:   os.Getenv("OPENAI_API_KEY"),
		OpenAIModel:    os.Getenv("OPENAI_MODEL"),
		OpenAIBaseURL:  os.Getenv("OPENAI_BASE_URL"),
		RedisURL:       os.Getenv("REDIS_URL"),
	}

	if cfg.RedisURL == "" {
		return nil, fmt.Errorf("REDIS_URL environment variable is not set")
	}

	if cfg.OpenAIAPIKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY environment variable is not set")
	}

	if cfg.OpenAIModel == "" {
		return nil, fmt.Errorf("OPENAI_MODEL environment variable is not set")
	}

	if cfg.OpenAIBaseURL == "" {
		return nil, fmt.Errorf("OPENAI_BASE_URL environment variable is not set")
	}

	return cfg, nil
}
