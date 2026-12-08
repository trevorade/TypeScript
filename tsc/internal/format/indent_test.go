package format_test

import (
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/format"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
	"gotest.tools/v3/assert"
)

func TestGetContainingList_NamedImports(t *testing.T) {
	t.Parallel()

	text := `import type {
    AAA,
    BBB,
} from "./bar";`

	sourceFile := parser.ParseSourceFile(ast.SourceFileParseOptions{
		FileName: "/test.ts",
		PathKey:  "/test.ts",
	}, text, core.ScriptKindTS)

	// Find ImportSpecifier nodes (AAA and BBB)
	var importSpecifiers []*ast.Node
	forEachDescendantOfKind(sourceFile.AsNode(), ast.KindImportSpecifier, func(node *ast.Node) {
		importSpecifiers = append(importSpecifiers, node)
	})

	assert.Assert(t, len(importSpecifiers) == 2, "Expected 2 import specifiers, got %d", len(importSpecifiers))

	// Test GetContainingList for each import specifier
	for _, specifier := range importSpecifiers {
		list := format.GetContainingList(specifier, sourceFile)
		assert.Assert(t, list != nil, "GetContainingList should return non-nil for import specifier")
		assert.Assert(t, len(list.Nodes) == 2, "Expected list with 2 elements, got %d", len(list.Nodes))
	}
}

func TestGetContainingList_FunctionType(t *testing.T) {
	t.Parallel()

	text := `type F = <T, U>(a: T, b: U) => void;`
	sourceFile := parser.ParseSourceFile(ast.SourceFileParseOptions{
		FileName: "/test.ts",
		PathKey:  "/test.ts",
	}, text, core.ScriptKindTS)

	var typeParams []*ast.Node
	forEachDescendantOfKind(sourceFile.AsNode(), ast.KindTypeParameter, func(node *ast.Node) {
		typeParams = append(typeParams, node)
	})
	assert.Equal(t, len(typeParams), 2)
	for _, tp := range typeParams {
		list := format.GetContainingList(tp, sourceFile)
		assert.Assert(t, list != nil, "GetContainingList should return non-nil for FunctionType type parameter")
		assert.Equal(t, len(list.Nodes), 2)
	}

	var params []*ast.Node
	forEachDescendantOfKind(sourceFile.AsNode(), ast.KindParameter, func(node *ast.Node) {
		params = append(params, node)
	})
	assert.Equal(t, len(params), 2)
	for _, p := range params {
		list := format.GetContainingList(p, sourceFile)
		assert.Assert(t, list != nil, "GetContainingList should return non-nil for FunctionType parameter")
		assert.Equal(t, len(list.Nodes), 2)
	}
}

func forEachDescendantOfKind(node *ast.Node, kind ast.Kind, action func(*ast.Node)) {
	node.ForEachChild(func(child *ast.Node) bool {
		if child.Kind == kind {
			action(child)
		}
		forEachDescendantOfKind(child, kind, action)
		return false
	})
}
