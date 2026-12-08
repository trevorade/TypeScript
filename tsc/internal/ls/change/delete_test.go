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

func TestDeleteBareArrowParameter(t *testing.T) {
	t.Parallel()

	t.Run("preserves surrounding spaces", func(t *testing.T) {
		t.Parallel()
		got := applyDeletes(t, "const f = x => 1;", func(sf *ast.SourceFile) []*ast.Node {
			return findNodesOfKind(sf.AsNode(), ast.KindParameter)
		})
		assert.Equal(t, got, "const f = () => 1;")
	})

	t.Run("at start of file", func(t *testing.T) {
		t.Parallel()
		got := applyDeletes(t, "x => 1;", func(sf *ast.SourceFile) []*ast.Node {
			return findNodesOfKind(sf.AsNode(), ast.KindParameter)
		})
		assert.Equal(t, got, "() => 1;")
	})
}

func TestDeleteAdjacentSameLineStatements(t *testing.T) {
	t.Parallel()

	t.Run("variable declaration and same-line assignment", func(t *testing.T) {
		t.Parallel()
		got := applyDeletes(t, "let a = 1; a = 2;", func(sf *ast.SourceFile) []*ast.Node {
			return []*ast.Node{
				sf.Statements.Nodes[0].AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes[0],
				sf.Statements.Nodes[1],
			}
		})
		assert.Equal(t, got, "")
	})

	t.Run("merged function and namespace on same line", func(t *testing.T) {
		t.Parallel()
		got := applyDeletes(t, "function f() {} namespace f {}", func(sf *ast.SourceFile) []*ast.Node {
			return sf.Statements.Nodes
		})
		assert.Equal(t, got, "")
	})

	t.Run("consecutive imports on same line", func(t *testing.T) {
		t.Parallel()
		got := applyDeletes(t, `import { a } from "./a"; import { b } from "./b";`, func(sf *ast.SourceFile) []*ast.Node {
			return sf.Statements.Nodes
		})
		assert.Equal(t, got, " ")
	})
}

func TestDeleteArrayBindingElementPreservesComma(t *testing.T) {
	t.Parallel()

	t.Run("same line", func(t *testing.T) {
		t.Parallel()
		got := applyDeletes(t, "const [a, b] = x;", func(sf *ast.SourceFile) []*ast.Node {
			return []*ast.Node{findNodesOfKind(sf.AsNode(), ast.KindBindingElement)[0]}
		})
		assert.Equal(t, got, "const [, b] = x;")
	})

	t.Run("newline before comma", func(t *testing.T) {
		t.Parallel()
		got := applyDeletes(t, "const [\n  a\n  , b\n] = x;", func(sf *ast.SourceFile) []*ast.Node {
			return []*ast.Node{findNodesOfKind(sf.AsNode(), ast.KindBindingElement)[0]}
		})
		assert.Equal(t, got, "const [\n  , b\n] = x;")
	})
}

func applyDeletes(t *testing.T, text string, pick func(*ast.SourceFile) []*ast.Node) string {
	t.Helper()

	const fileName = "/test.ts"
	sourceFile := parser.ParseSourceFile(ast.SourceFileParseOptions{
		FileName: fileName,
		PathKey:  fileName,
	}, text, core.ScriptKindTS)

	lineMap := lsconv.ComputeLSPLineStarts(text)
	converters := lsconv.NewConverters(lsproto.PositionEncodingKindUTF16, func(_ tspath.RootedFilePath) *lsconv.LSPLineMap {
		return lineMap
	})
	tracker := change.NewTracker(t.Context(), &core.CompilerOptions{}, lsutil.GetDefaultFormatCodeSettings(), converters)

	for _, node := range pick(sourceFile) {
		tracker.Delete(sourceFile, node)
	}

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

func findNodesOfKind(root *ast.Node, kind ast.Kind) []*ast.Node {
	var result []*ast.Node
	var walk func(*ast.Node)
	walk = func(n *ast.Node) {
		n.ForEachChild(func(child *ast.Node) bool {
			if child.Kind == kind {
				result = append(result, child)
			}
			walk(child)
			return false
		})
	}
	walk(root)
	return result
}
