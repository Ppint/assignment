// biome-ignore-all lint/suspicious/noArrayIndexKey: line indexed
"use client";

import { CircleAlert } from "lucide-react";

import type { LintIssue } from "@/app/types/lint/POST";
import { CodeBlock, CodeBlockContent } from "@/components/ui/code-block";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";

type LintIssuesByRange = Map<number, LintIssue[]>;

type LintResultProps = {
  issues: LintIssue[];
  line: number;
  openIssueLine: number | null;
  onCloseIssueLine: () => void;
  onToggleIssueLine: (line: number) => void;
};

export function LintIssuesByRange(
  issues: LintIssue[],
  lineCount: number,
): LintIssuesByRange {
  const result: LintIssuesByRange = new Map();

  for (const issue of issues) {
    const { startLine, endLine } = issue.range;
    if (startLine < 1 || startLine > endLine || startLine > lineCount) {
      continue;
    }

    const lineIssues = result.get(startLine) ?? [];
    lineIssues.push(issue);
    result.set(startLine, lineIssues);
  }

  return result;
}

export function LintResult({
  issues,
  line,
  openIssueLine,
  onCloseIssueLine,
  onToggleIssueLine,
}: LintResultProps) {
  return (
    <Tooltip
      open={openIssueLine === line}
      onOpenChange={(open, details) => {
        if (!open && ["escape-key", "outside-press"].includes(details.reason)) {
          onCloseIssueLine();
        }
      }}
    >
      <TooltipTrigger
        type="button"
        closeOnClick={false}
        onClick={() => onToggleIssueLine(line)}
        className="pointer-events-auto relative z-50 ms-2 inline-flex size-6 shrink-0 align-middle rounded-full bg-destructive p-1 text-white shadow-sm hover:bg-destructive/80 focus-visible:ring-2 focus-visible:ring-ring"
      >
        <CircleAlert className="size-4" />
      </TooltipTrigger>

      <TooltipContent
        side="left"
        align="start"
        sideOffset={8}
        className="dark w-72 space-y-3 whitespace-normal"
      >
        <p className="font-semibold">
          {issues.some((issue) => issue.range.endLine !== line)
            ? `Lines ${line}-${Math.max(...issues.map((issue) => issue.range.endLine))}`
            : `Line ${line}`}
        </p>

        {issues.map((issue, index) => (
          <div key={index} className="space-y-1 text-sm">
            <p>{issue.explanation}</p>

            {issue.fix && (
              <div className="space-y-1">
                <p className="text-xs font-medium text-muted-foreground">
                  Suggested fix
                </p>
                <CodeBlock size="sm">
                  <CodeBlockContent className="max-h-32 px-3 py-2 text-xs" wrap>
                    {issue.fix}
                  </CodeBlockContent>
                </CodeBlock>
              </div>
            )}
          </div>
        ))}
      </TooltipContent>
    </Tooltip>
  );
}
