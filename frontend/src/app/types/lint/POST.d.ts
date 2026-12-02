import type { CodeLanguage } from "@/lib/code-snippet-store";

export interface LintRequest {
  code: string;
  language: CodeLanguage;
}

export interface LintIssue {
  range: {
    startLine: number;
    endLine: number;
  };
  explanation: string;
  fix: string;
}

export interface LintResponse {
  issues: LintIssue[];
}

export interface LintApiError {
  error?: string;
}
