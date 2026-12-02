package prompt

import "fmt"

func BuildUserPrompt(language, code string) string {
    return fmt.Sprintf(`
Review the following source code.

Programming language: %s

<source_code>
%s
</source_code>

Identify logical errors and suggest corrections.
`, language, code)
}