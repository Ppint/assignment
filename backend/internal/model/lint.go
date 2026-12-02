package model

type LintRequest struct {
	Language string `json:"language" binding:"required"`
	Code     string `json:"code" binding:"required"`
}

type LintIssue struct {
	Line    int    `json:"line"`
	Explanation string `json:"explanation"`
	Fix	 	string `json:"fix"`
}

type LintResponse struct {
	Issues []LintIssue `json:"issues"`
}