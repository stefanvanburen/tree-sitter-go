package tree_sitter_go_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_go "github.com/stefanvanburen/tree-sitter-go/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	parser := tree_sitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(tree_sitter.NewLanguage(tree_sitter_go.Language())); err != nil {
		t.Fatalf("Error loading Go grammar: %v", err)
	}

	tree := parser.Parse([]byte("package main\n"), nil)
	defer tree.Close()
	if root := tree.RootNode(); root.HasError() {
		t.Errorf("Error parsing Go source: %s", root.ToSexp())
	}
}
