package main

import (
	"errors"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/ppint/assignment/backend/docs"
	"github.com/ppint/assignment/backend/internal/ai"
	"github.com/ppint/assignment/backend/internal/cache"
	"github.com/ppint/assignment/backend/internal/config"
	"github.com/ppint/assignment/backend/internal/handler"
	"github.com/ppint/assignment/backend/internal/router"
	"github.com/ppint/assignment/backend/internal/service"
)

// @title Multi-language Linter API
// @version 1.0
// @description API for linter.
// @BasePath /
// @schemes http
func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("Error loading .env file: %v", err)
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	aiClient := ai.NewOpenAIClient(cfg.OpenAIAPIKey, cfg.OpenAIModel, cfg.OpenAIBaseURL)
	redisCache, err := cache.NewRedisCache(cfg.RedisURL)
	if err != nil {
		log.Fatalf("Failed to configure Redis cache: %v", err)
	}
	defer func() {
		if err := redisCache.Close(); err != nil {
			log.Printf("failed to close Redis connection: %v", err)
		}
	}()

	lintService := service.NewLintService(aiClient, redisCache)
	lintHandler := handler.NewLintHandler(lintService)

	r := router.SetupRouter(lintHandler)

	if err := r.Run(); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
