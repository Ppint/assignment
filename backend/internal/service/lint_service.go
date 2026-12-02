package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/ppint/assignment/backend/internal/ai"
	"github.com/ppint/assignment/backend/internal/cache"
	"github.com/ppint/assignment/backend/internal/model"
	"github.com/ppint/assignment/backend/internal/prompt"
)

const lintCacheTTL = 24 * time.Hour

type LintService struct {
	aiClient ai.Client
	cache    cache.Cache
}

func NewLintService(aiClient ai.Client, cache cache.Cache) *LintService {
	return &LintService{
		aiClient: aiClient,
		cache:    cache,
	}
}

func (s *LintService) LintCode(ctx context.Context, req *model.LintRequest) (*model.LintResponse, error) {
	key := lintCacheKey(req.Language, req.Code)
	if s.cache != nil {
		cached, err := s.cache.Get(ctx, key)
		switch {
		case err == nil:
			var response model.LintResponse
			if err := json.Unmarshal(cached, &response); err == nil {
				return &response, nil
			} else {
				log.Printf("failed to decode cached lint response: %v", err)
			}
		case !errors.Is(err, cache.ErrCacheMiss):
			log.Printf("failed to read lint cache: %v", err)
		}
	}

	systemPrompt := prompt.SystemPrompt
	userPrompt := prompt.BuildUserPrompt(req.Language, req.Code)

	response, err := s.aiClient.LintCode(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, err
	}

	if s.cache != nil && response != nil {
		cached, err := json.Marshal(response)
		if err != nil {
			log.Printf("failed to encode lint response for cache: %v", err)
		} else if err := s.cache.Set(ctx, key, cached, lintCacheTTL); err != nil {
			log.Printf("failed to write lint cache: %v", err)
		}
	}

	return response, nil
}

func lintCacheKey(language, code string) string {
	hash := sha256.Sum256([]byte(language + "\x00" + code))
	return "lint:v2:" + hex.EncodeToString(hash[:])
}
