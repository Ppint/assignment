package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	model "github.com/ppint/assignment/backend/internal/model"
)

func TestLintHandlerBadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := &LintHandler{}

	router := gin.New()
	router.POST("/lint", handler.LintHandler)

	tests := []struct {
		name    string
		payload model.LintRequest
	}{
		{
			name:    "Missing Language",
			payload: model.LintRequest{Code: "package main\n\nfunc main() {}"},
		},
		{
			name:    "Missing Code",
			payload: model.LintRequest{Language: "go"},
		},
		{
			name:    "Empty Payload",
			payload: model.LintRequest{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bodyBytes, err := json.Marshal(tc.payload)
			if err != nil {
				t.Fatalf("Failed to marshal request: %v", err)
			}

			httpReq, err := http.NewRequest(http.MethodPost, "/lint", bytes.NewBuffer(bodyBytes))
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}
			httpReq.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, httpReq)

			if w.Code != http.StatusBadRequest {
				t.Errorf("Expected status code %d, got %d. Body: %s", http.StatusBadRequest, w.Code, w.Body.String())
			}
		})
	}
}
