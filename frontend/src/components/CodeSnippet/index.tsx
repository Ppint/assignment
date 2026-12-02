// biome-ignore-all lint/suspicious/noArrayIndexKey: editor lines and lint responses are positional
"use client";

import { LoaderCircle } from "lucide-react";
import { useState } from "react";
import { useShallow } from "zustand/react/shallow";

import { Button } from "@/components/ui/button";
import {
	CodeBlock,
	CodeBlockFooter,
	CodeBlockHeader,
	CodeBlockTitle,
} from "@/components/ui/code-block";
import {
	Select,
	SelectContent,
	SelectItem,
	SelectTrigger,
	SelectValue,
} from "@/components/ui/select";
import { useLint } from "@/hooks/use-lint";
import {
	type CodeLanguage,
	useCodeSnippetStore,
} from "@/lib/code-snippet-store";

import { CodeEditor } from "./code-editor";

const languages: CodeLanguage[] = ["python", "go", "typescript"];

export function CodeSnippet() {
	const { code, language, setCode, setLanguage } = useCodeSnippetStore(
		useShallow((state) => ({
			code: state.code,
			language: state.language,
			setCode: state.setCode,
			setLanguage: state.setLanguage,
		})),
	);

	const [openIssueLine, setOpenIssueLine] = useState<number | null>(null);

	const lintMutation = useLint();

	const isCurrentMutation =
		lintMutation.variables?.code === code &&
		lintMutation.variables?.language === language;

	const lintIssues = isCurrentMutation ? lintMutation.data?.issues : undefined;

	const lintError = isCurrentMutation ? lintMutation.errorMessage : null;

	return (
		<div className="dark w-full max-w-3xl">
			<CodeBlock>
				<CodeBlockHeader className="pb-3">
					<CodeBlockTitle>Code Snippet</CodeBlockTitle>
					<Select
						value={language}
						onValueChange={(value) => {
							setOpenIssueLine(null);
							setLanguage(value as CodeLanguage);
						}}
					>
						<SelectTrigger className="ms-auto min-w-32">
							<SelectValue />
						</SelectTrigger>
						<SelectContent align="end" className="dark">
							{languages.map((language) => (
								<SelectItem key={language} value={language}>
									{language}
								</SelectItem>
							))}
						</SelectContent>
					</Select>
				</CodeBlockHeader>
				<CodeEditor
					code={code}
					issues={lintIssues ?? []}
					isPending={lintMutation.isPending}
					language={language}
					onCodeChange={(nextCode) => {
						setOpenIssueLine(null);
						setCode(nextCode);
					}}
					onCloseIssueLine={() => setOpenIssueLine(null)}
					onToggleIssueLine={(line) =>
						setOpenIssueLine((current) => (current === line ? null : line))
					}
					openIssueLine={openIssueLine}
				/>
				{lintIssues !== undefined && (
					<div className="border-t border-border/60 px-4 py-3">
						<p>{lintIssues.length} error(s) found.</p>
					</div>
				)}
				<CodeBlockFooter className="border-t border-border/60 pt-3">
					{lintError && <p className="text-sm text-destructive">{lintError}</p>}
					{lintMutation.isPending && (
						<output className="text-sm text-muted-foreground">Linting…</output>
					)}
					<Button
						className="ms-auto"
						disabled={lintMutation.isPending}
						onClick={() => {
							setOpenIssueLine(null);
							lintMutation.mutate({ code, language });
						}}
						type="button"
					>
						{lintMutation.isPending && (
							<LoaderCircle className="animate-spin" />
						)}
						Lint
					</Button>
				</CodeBlockFooter>
			</CodeBlock>
		</div>
	);
}
