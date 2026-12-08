package change_test

import (
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/ls/change"
	"github.com/microsoft/TypeScript/tsc/internal/ls/lsconv"
	"github.com/microsoft/TypeScript/tsc/internal/ls/lsutil"
	"github.com/microsoft/TypeScript/tsc/internal/lsp/lsproto"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
	"github.com/microsoft/TypeScript/tsc/internal/spanmap"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"gotest.tools/v3/assert"
)

func TestDeleteFunctionTypeParameter(t *testing.T) {
	t.Parallel()

	t.Run("non-sole type parameter", func(t *testing.T) {
		t.Parallel()
		got := applyFunctionTypeDelete(t, "type F = <T, U>(x: U) => void;", ast.KindTypeParameter)
		assert.Equal(t, got, "type F = <U>(x: U) => void;")
	})

	t.Run("non-sole parameter", func(t *testing.T) {
		t.Parallel()
		got := applyFunctionTypeDelete(t, "type F = (a: number, b: string) => void;", ast.KindParameter)
		assert.Equal(t, got, "type F = (b: string) => void;")
	})
}

func applyFunctionTypeDelete(t *testing.T, text string, kind ast.Kind) string {
	t.Helper()

	const fileName = "/test.ts"
	sourceFile := parser.ParseSourceFile(ast.SourceFileParseOptions{
		FileName: fileName,
		PathKey:  fileName,
	}, text, core.ScriptKindTS)

	var target *ast.Node
	var walk func(*ast.Node) bool
	walk = func(n *ast.Node) bool {
		return n.ForEachChild(func(child *ast.Node) bool {
			if child.Kind == kind {
				target = child
				return true
			}
			return walk(child)
		})
	}
	walk(sourceFile.AsNode())
	assert.Assert(t, target != nil)

	lineMap := lsconv.ComputeLSPLineStarts(text)
	converters := lsconv.NewConverters(lsproto.PositionEncodingKindUTF16, func(_ tspath.RootedFilePath) *lsconv.LSPLineMap {
		return lineMap
	})
	tracker := change.NewTracker(t.Context(), &core.CompilerOptions{}, lsutil.GetDefaultFormatCodeSettings(), converters)
	tracker.Delete(sourceFile, target)

	changes, unmappable := tracker.GetChanges()
	assert.Equal(t, len(unmappable), 0)

	edits := changes[tspath.RootedFilePath(fileName)]
	textChanges := make([]core.TextChange, 0, len(edits))
	for _, edit := range edits {
		spans := converters.FromLSPRangeForSourceFile(sourceFile, edit.Range, spanmap.FeatureAll)
		assert.Equal(t, len(spans), 1)
		textChanges = append(textChanges, core.TextChange{
			TextRange: spans[0].Span,
			NewText:   edit.NewText,
		})
	}
	return core.ApplyBulkEdits(text, textChanges)
}
