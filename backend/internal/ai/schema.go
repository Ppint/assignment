package ai

var lintResponseSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"issues": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"range": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"startLine": map[string]any{
								"type": "integer",
							},
							"endLine": map[string]any{
								"type": "integer",
							},
						},
						"required":             []string{"startLine", "endLine"},
						"additionalProperties": false,
					},
					"explanation": map[string]any{
						"type": "string",
					},
					"fix": map[string]any{
						"type": "string",
					},
				},
				"required": []string{
					"range",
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
