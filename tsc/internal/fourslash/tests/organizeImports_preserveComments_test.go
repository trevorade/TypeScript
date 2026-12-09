package fourslash_test

import (
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/fourslash"
	"github.com/microsoft/TypeScript/tsc/internal/lsp/lsproto"
	"github.com/microsoft/TypeScript/tsc/internal/testutil"
)

func TestOrganizeImports_preserveNonFirstComments(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name: "inlineBlockCommentOnSecondImport",
			content: `import { formatDate } from "./date";
/* billing */ import { calculateTotal } from "./billing";

console.log(formatDate, calculateTotal);`,
			expected: `/* billing */ import { calculateTotal } from "./billing";
import { formatDate } from "./date";

console.log(formatDate, calculateTotal);`,
		},
		{
			name: "multilineBlockCommentSharingClosingLineOnImport",
			content: `import { formatDate } from "./date";
/* Needed for
billing */ import { calculateTotal } from "./billing";

console.log(formatDate, calculateTotal);`,
			expected: `/* Needed for
billing */ import { calculateTotal } from "./billing";
import { formatDate } from "./date";

console.log(formatDate, calculateTotal);`,
		},
		{
			name: "inlineBlockCommentOnSecondExport",
			content: `export { formatDate } from "./date";
/* billing */ export { calculateTotal } from "./billing";

export const ready = true;`,
			expected: `/* billing */ export { calculateTotal } from "./billing";
export { formatDate } from "./date";

export const ready = true;`,
		},
		{
			name: "multilineBlockCommentSharingClosingLineOnExport",
			content: `export { formatDate } from "./date";
/* Needed for
billing */ export { calculateTotal } from "./billing";

export const ready = true;`,
			expected: `/* Needed for
billing */ export { calculateTotal } from "./billing";
export { formatDate } from "./date";

export const ready = true;`,
		},
		{
			name: "headerCommentNotDuplicatedOnFirstImport",
			content: `// File header
import { formatDate } from "./date";
/* billing */ import { calculateTotal } from "./billing";

console.log(formatDate, calculateTotal);`,
			expected: `// File header
/* billing */ import { calculateTotal } from "./billing";
import { formatDate } from "./date";

console.log(formatDate, calculateTotal);`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer testutil.RecoverAndFail(t, "Panic on fourslash test")
			f, done := fourslash.NewFourslash(t, nil /*capabilities*/, tc.content)
			defer done()
			f.VerifyOrganizeImports(t, tc.expected, lsproto.CodeActionKindSourceOrganizeImportsTs, nil)
		})
	}
}
