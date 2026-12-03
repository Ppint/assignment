import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { LintIssue } from "@/app/types/lint/POST";

import { CodeEditor } from "./code-editor";

vi.mock("@/hooks/use-highlighted-code", () => ({
	useHighlightedCode: (code: string) =>
		(code.endsWith("\n") ? code.slice(0, -1) : code).split("\n"),
}));

afterEach(cleanup);

function renderEditor({
	code = "test",
	isPending = false,
	issues = [],
	onCodeChange = vi.fn(),
	onCloseIssueLine = vi.fn(),
	onToggleIssueLine = vi.fn(),
	openIssueLine = null,
}: {
	code?: string;
	isPending?: boolean;
	issues?: LintIssue[];
	onCodeChange?: (code: string) => void;
	onCloseIssueLine?: () => void;
	onToggleIssueLine?: (line: number) => void;
	openIssueLine?: number | null;
} = {}) {
	return render(
		<CodeEditor
			code={code}
			isPending={isPending}
			language="typescript"
			issues={issues}
			openIssueLine={openIssueLine}
			onCodeChange={onCodeChange}
			onCloseIssueLine={onCloseIssueLine}
			onToggleIssueLine={onToggleIssueLine}
		/>,
	);
}

describe("CodeEditor", () => {
	it("renders each line, even an empty line", () => {
		const { container } = renderEditor({ code: "first line\n" });

		expect(
			container.querySelectorAll('[data-slot="code-block-line"]'),
		).toHaveLength(2);
	});

	it("change value on edit", () => {
		const onCodeChange = vi.fn();

		const textarea = screen.getByRole("textbox");

		fireEvent.change(textarea, { target: { value: "updated code" } });
		expect(onCodeChange).toHaveBeenCalledWith("updated code");
	});

	it("disable edit and display loading when pending", () => {
		const { container } = renderEditor({ isPending: true });

		expect(screen.getByRole("textbox")).toHaveProperty("disabled", true);
		expect(container.querySelector(".animate-spin")).not.toBeNull();
	});

	it("highlights lint issue", () => {
		const { container } = renderEditor({
			issues: [
				{
					range: { startLine: 1, endLine: 20 },
					explanation: "Something something",
					fix: "",
				},
			],
		});
		const lines = container.querySelectorAll('[data-slot="code-block-line"]');

		expect(lines).toHaveLength(2);
		expect(lines[0].className).toContain("bg-destructive/15");
		expect(lines[1].className).toContain("bg-destructive/15");
	});

	it("show the issue details when clicked on exclamation button", () => {
		const onToggleIssueLine = vi.fn();
		const { container } = renderEditor({
			issues: [
				{
					range: { startLine: 2, endLine: 2 },
					explanation: "Something something",
					fix: "",
				},
			],
			onToggleIssueLine,
		});
		const issueButton = container.querySelector("button");

		if (!issueButton) {
			throw new Error("Expected an issue button to render");
		}

		fireEvent.click(issueButton);

		expect(onToggleIssueLine).toHaveBeenCalledWith(2);
	});
});
