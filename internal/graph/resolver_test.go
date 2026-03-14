package graph

import (
	"testing"

	"github.com/jayshiai/gnom/internal/types"
)

func TestResolver_SingleMatchResolved(t *testing.T) {
	nodes := []types.RawNode{
		{ID: "caller", Name: "Caller", Type: "function", CallSites: []types.CallSite{{CalleeName: "Foo"}}},
		{ID: "foo", Name: "Foo", Type: "function"},
	}

	builder := NewBuilder()
	graph, _ := builder.Build(nodes)

	resolver := NewResolver()
	resolver.Resolve(graph)

	found := false
	for _, edge := range graph.Edges {
		if edge.From == "caller" && edge.ToName == "Foo" {
			found = true
			if edge.Resolution != "resolved" {
				t.Errorf("edge resolution = %q, want resolved", edge.Resolution)
			}
			if edge.To != "foo" {
				t.Errorf("edge.To = %q, want foo", edge.To)
			}
		}
	}
	if !found {
		t.Error("expected edge from caller to Foo")
	}
}

func TestResolver_NoMatchUnresolved(t *testing.T) {
	nodes := []types.RawNode{
		{ID: "caller", Name: "Caller", Type: "function", CallSites: []types.CallSite{{CalleeName: "ExternalFunc"}}},
	}

	builder := NewBuilder()
	graph, _ := builder.Build(nodes)

	resolver := NewResolver()
	resolver.Resolve(graph)

	if len(graph.Edges) == 0 {
		t.Fatal("expected at least one edge")
	}

	edge := graph.Edges[0]
	if edge.Resolution != "unresolved" {
		t.Errorf("resolution = %q, want unresolved", edge.Resolution)
	}
	if edge.To != "" {
		t.Errorf("edge.To = %q, want empty", edge.To)
	}
	if edge.ToName != "ExternalFunc" {
		t.Errorf("edge.ToName = %q, want ExternalFunc", edge.ToName)
	}
}

func TestResolver_FanInComputed(t *testing.T) {
	nodes := []types.RawNode{
		{ID: "a", Name: "A", Type: "function", CallSites: []types.CallSite{{CalleeName: "Target"}}},
		{ID: "b", Name: "B", Type: "function", CallSites: []types.CallSite{{CalleeName: "Target"}}},
		{ID: "target", Name: "Target", Type: "function"},
	}

	builder := NewBuilder()
	graph, _ := builder.Build(nodes)

	resolver := NewResolver()
	resolver.Resolve(graph)

	target := graph.Nodes["target"]
	if target.FanIn != 2 {
		t.Errorf("FanIn = %d, want 2", target.FanIn)
	}
}

func TestResolver_FanOutComputed(t *testing.T) {
	nodes := []types.RawNode{
		{ID: "caller", Name: "Caller", Type: "function", CallSites: []types.CallSite{
			{CalleeName: "A"},
			{CalleeName: "B"},
		}},
		{ID: "a", Name: "A", Type: "function"},
		{ID: "b", Name: "B", Type: "function"},
	}

	builder := NewBuilder()
	graph, _ := builder.Build(nodes)

	resolver := NewResolver()
	resolver.Resolve(graph)

	caller := graph.Nodes["caller"]
	if caller.FanOut != 2 {
		t.Errorf("FanOut = %d, want 2", caller.FanOut)
	}
}

func TestResolver_CalledByPopulated(t *testing.T) {
	nodes := []types.RawNode{
		{ID: "caller", Name: "Caller", Type: "function", CallSites: []types.CallSite{{CalleeName: "Target"}}},
		{ID: "target", Name: "Target", Type: "function"},
	}

	builder := NewBuilder()
	graph, _ := builder.Build(nodes)

	resolver := NewResolver()
	resolver.Resolve(graph)

	target := graph.Nodes["target"]
	if len(target.CalledBy) != 1 {
		t.Errorf("len(CalledBy) = %d, want 1", len(target.CalledBy))
	}
	if len(target.CalledBy) > 0 && target.CalledBy[0] != "caller" {
		t.Errorf("CalledBy[0] = %q, want caller", target.CalledBy[0])
	}
}

func TestResolver_SelfRecursionResolved(t *testing.T) {
	nodes := []types.RawNode{
		{ID: "factorial", Name: "factorial", Type: "function", CallSites: []types.CallSite{{CalleeName: "factorial"}}},
	}

	builder := NewBuilder()
	graph, _ := builder.Build(nodes)

	resolver := NewResolver()
	resolver.Resolve(graph)

	node := graph.Nodes["factorial"]
	if len(node.Calls) != 1 {
		t.Errorf("len(Calls) = %d, want 1", len(node.Calls))
	}
	if len(node.Calls) > 0 && node.Calls[0] != "factorial" {
		t.Errorf("Calls[0] = %q, want factorial", node.Calls[0])
	}
}
