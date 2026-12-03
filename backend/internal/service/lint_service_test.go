package service

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/ppint/assignment/backend/internal/model"
)

type testAIClient struct {
	response     *model.LintResponse
	err          error
	systemPrompt string
	userPrompt   string
}

func (f *testAIClient) LintCode(_ context.Context, systemPrompt, userPrompt string) (*model.LintResponse, error) {
	f.systemPrompt = systemPrompt
	f.userPrompt = userPrompt
	return f.response, f.err
}

func TestLintCodeCallsAIWithExpectedPrompts(t *testing.T) {
	request := &model.LintRequest{Language: "python", Code: "print('hello world')"}
	expected := &model.LintResponse{Issues: []model.LintIssue{}}
	client := &testAIClient{response: expected}

	service := NewLintService(client, nil)

	response, err := service.LintCode(context.Background(), request)
	if err != nil {
		t.Fatalf("LintCode() error = %v", err)
	}
	if !reflect.DeepEqual(response, expected) {
		t.Fatalf("LintCode() response not match: got = %#v, expected = %#v", response, expected)
	}
	if client.systemPrompt == "" || client.userPrompt == "" {
		t.Error("LintCode() expected non-empty prompts, got empty")
	}
	if !stringContains(client.userPrompt, request.Code) {
		t.Error("LintCode() does not contain code")
	}
}

func TestLintCodeReturnsAIError(t *testing.T) {
	expectedErr := errors.New("AI request failed")
	client := &testAIClient{err: expectedErr}
	service := NewLintService(client, nil)

	request := &model.LintRequest{Language: "go", Code: "code"}
	response, err := service.LintCode(context.Background(), request)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("LintCode() mismatched error: got = %v, expected = %v", err, expectedErr)
	}
	if response != nil {
		t.Errorf("LintCode() mismatched response: got = %#v, expected = nil", response)
	}
}
