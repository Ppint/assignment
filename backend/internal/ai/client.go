package ai

import (
	"context"
	"github.com/ppint/assignment/backend/internal/model"
)

type Client interface {
	LintCode(
		ctx context.Context,
		sysPrompt string,
		userPrompt string,
	) (*model.LintResponse, error)
}
