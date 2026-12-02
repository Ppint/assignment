package ai

import (
	"context"
	"encoding/json"
	"fmt"
	openai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
	"github.com/ppint/assignment/backend/internal/model"
)

type OpenAIClient struct {
	client openai.Client
	model  string
}

func NewOpenAIClient(apiKey, modelName, baseURL string) *OpenAIClient {
	options := []option.RequestOption{
		option.WithAPIKey(apiKey),
	}

	if baseURL != "" {
		options = append(options, option.WithBaseURL(baseURL))
	}

	return &OpenAIClient{
		client: openai.NewClient(options...),
		model:  modelName,
	}
}

func (c *OpenAIClient) LintCode(
	ctx context.Context,
	systemPrompt string,
	userPrompt string,
) (*model.LintResponse, error) {

	completion, err := c.client.Chat.Completions.New(
		ctx,
		openai.ChatCompletionNewParams{
			Model: openai.ChatModel(c.model),
			Messages: []openai.ChatCompletionMessageParamUnion{
				openai.SystemMessage(systemPrompt),
				openai.UserMessage(userPrompt),
			},
			ResponseFormat: openai.ChatCompletionNewParamsResponseFormatUnion{
				OfJSONSchema: &shared.ResponseFormatJSONSchemaParam{
					JSONSchema: shared.ResponseFormatJSONSchemaJSONSchemaParam{
						Name:   "lint_response",
						Strict: openai.Bool(true),
						Schema: lintResponseSchema,
					},
				},
			},
		},
	)

	if err != nil {
		return nil, fmt.Errorf("openai completion failed: %w", err)
	}

	if len(completion.Choices) == 0 {
		return nil, fmt.Errorf("no choices returned from OpenAI")
	}

	message := completion.Choices[0].Message

	var result model.LintResponse

	if err := json.Unmarshal([]byte(message.Content), &result); err != nil {
		return nil, fmt.Errorf("failed to decode lint response: %w", err)
	}

	return &result, nil
}
