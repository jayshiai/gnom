package graph

import (
	"testing"

	"github.com/jayshiai/gnom/internal/types"
)

func TestBuilder_AllNodesPresent(t *testing.T) {
	nodes := []types.RawNode{
		{ID: "a", Name: "FuncA", Type: "function", Language: "go"},
		{ID: "b", Name: "FuncB", Type: "function", Language: "go"},
		{ID: "c", Name: "FuncC", Type: "function", Language: "go"},
	}

	builder := NewBuilder()
	graph, err := builder.Build(nodes)
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	if len(graph.Nodes) != 3 {
		t.Errorf("len(Nodes) = %d, want 3", len(graph.Nodes))
	}
}

func TestBuilder_NodeIDsPreserved(t *testing.T) {
	nodes := []types.RawNode{
		{ID: "id1", Name: "FuncA", Type: "function"},
		{ID: "id2", Name: "FuncB", Type: "function"},
	}

	builder := NewBuilder()
	graph, err := builder.Build(nodes)
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	if _, ok := graph.Nodes["id1"]; !ok {
		t.Error("expected node id1 in graph")
	}
	if _, ok := graph.Nodes["id2"]; !ok {
		t.Error("expected node id2 in graph")
	}
}

func TestBuilder_EmptyInput(t *testing.T) {
	builder := NewBuilder()
	graph, err := builder.Build([]types.RawNode{})
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	if len(graph.Nodes) != 0 {
		t.Errorf("len(Nodes) = %d, want 0", len(graph.Nodes))
	}
	if len(graph.Edges) != 0 {
		t.Errorf("len(Edges) = %d, want 0", len(graph.Edges))
	}
}

func TestBuilder_MetaLanguageBreakdown(t *testing.T) {
	nodes := []types.RawNode{
		{ID: "a", Name: "FuncA", Type: "function", Language: "go"},
		{ID: "b", Name: "FuncB", Type: "function", Language: "go"},
		{ID: "c", Name: "FuncC", Type: "function", Language: "python"},
	}

	builder := NewBuilder()
	graph, err := builder.Build(nodes)
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	if graph.Meta.Languages["go"] != 2 {
		t.Errorf("go count = %d, want 2", graph.Meta.Languages["go"])
	}
	if graph.Meta.Languages["python"] != 1 {
		t.Errorf("python count = %d, want 1", graph.Meta.Languages["python"])
	}
}

func TestBuilder_DuplicateIDError(t *testing.T) {
	nodes := []types.RawNode{
		{ID: "same", Name: "FuncA", Type: "function"},
		{ID: "same", Name: "FuncB", Type: "function"},
	}

	builder := NewBuilder()
	_, err := builder.Build(nodes)
	if err == nil {
		t.Error("expected error for duplicate IDs")
	}
}
