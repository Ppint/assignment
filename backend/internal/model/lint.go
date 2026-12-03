package model

type LintRequest struct {
	Language string `json:"language" binding:"required" enums:"typescript,python,go" example:"typescript"`
	Code     string `json:"code" binding:"required" example:"const answer = 1;"`
}

type LintIssueRange struct {
	StartLine int `json:"startLine"`
	EndLine   int `json:"endLine"`
}

type LintIssue struct {
	Range       LintIssueRange `json:"range"`
	Explanation string         `json:"explanation"`
	Fix         string         `json:"fix"`
}

type LintResponse struct {
	Issues []LintIssue `json:"issues"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type HealthResponse struct {
	Status string `json:"status"`
}
