// biome-ignore-all lint/suspicious/noArrayIndexKey: line indexed
"use client";

import { LoaderCircle } from "lucide-react";
import { useRef } from "react";

import type { LintIssue } from "@/app/types/lint/POST";
import { CodeBlockContent, CodeBlockLine } from "@/components/ui/code-block";
import { useHighlightedCode } from "@/hooks/use-highlighted-code";
import type { CodeLanguage } from "@/lib/code-snippet-store";

import { LintIssuesByRange, LintResult } from "./lint-result";

type CodeEditorProps = {
	code: string;
	isPending: boolean;
	language: CodeLanguage;
	issues: LintIssue[];
	openIssueLine: number | null;
	onCodeChange: (code: string) => void;
	onCloseIssueLine: () => void;
	onToggleIssueLine: (line: number) => void;
};

export function CodeEditor({
	code,
	isPending,
	language,
	issues,
	openIssueLine,
	onCodeChange,
	onCloseIssueLine,
	onToggleIssueLine,
}: CodeEditorProps) {
	const highlightedLines = useHighlightedCode(code, language);
	const highlightedRef = useRef<HTMLPreElement>(null);

	const lines = code.endsWith("\n")
		? [...highlightedLines, ""]
		: highlightedLines;

	const issuesByLine = LintIssuesByRange(issues, lines.length);
	const highlightedIssueLines = new Set<number>();

	for (const issue of issues) {
		const startLine = Math.max(1, issue.range.startLine);
		const endLine = Math.min(lines.length, issue.range.endLine);
		for (let line = startLine; line <= endLine; line += 1) {
			highlightedIssueLines.add(line);
		}
	}

	return (
		<div className="relative min-h-64 border-t border-border/60">
			<CodeBlockContent
				ref={highlightedRef}
				wrap={false}
				lineNumbers
				className="pointer-events-none absolute inset-0 z-20 m-0 overflow-hidden px-4 pt-2 pb-4 font-mono text-sm leading-6"
			>
				{lines.map((line, index) => (
					<CodeBlockLine
						key={index}
						className={
							highlightedIssueLines.has(index + 1)
								? "bg-destructive/15"
								: undefined
						}
					>
						{line}
						{issuesByLine.has(index + 1) && (
							<LintResult
								issues={issuesByLine.get(index + 1) ?? []}
								line={index + 1}
								onCloseIssueLine={onCloseIssueLine}
								onToggleIssueLine={onToggleIssueLine}
								openIssueLine={openIssueLine}
							/>
						)}
					</CodeBlockLine>
				))}
			</CodeBlockContent>

			<textarea
				autoCapitalize="off"
				autoComplete="off"
				autoCorrect="off"
				className="relative block min-h-64 w-full resize-y overflow-auto scrollbar-thin bg-transparent ps-12 pe-4 pt-2 pb-4 font-mono text-sm leading-6 text-transparent caret-foreground selection:bg-primary/20 selection:text-transparent outline-none"
				disabled={isPending}
				onChange={(event) => onCodeChange(event.target.value)}
				onScroll={(event) => {
					const { scrollLeft, scrollTop } = event.currentTarget;

					if (highlightedRef.current) {
						highlightedRef.current.scrollTop = scrollTop;
						highlightedRef.current.scrollLeft = scrollLeft;
					}
				}}
				spellCheck={false}
				value={code}
				wrap="off"
			/>

			{isPending && (
				<div className="absolute inset-0 z-30 flex items-center justify-center bg-background/50">
					<LoaderCircle className="size-6 animate-spin text-muted-foreground" />
				</div>
			)}
		</div>
	);
}
