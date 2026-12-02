package model

type LintRequest struct {
	Language string `json:"language" binding:"required"`
	Code     string `json:"code" binding:"required"`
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
