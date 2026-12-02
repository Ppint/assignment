package ai

var lintResponseSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"issues": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"line": map[string]any{
						"type": "integer",
					},
					"explanation": map[string]any{
						"type": "string",
					},
					"fix": map[string]any{
						"type": "string",
					},
				},
				"required": []string{
					"line",
					"explanation",
					"fix",
				},
				"additionalProperties": false,
			},
		},
	},
	"required":             []string{"issues"},
	"additionalProperties": false,
}
