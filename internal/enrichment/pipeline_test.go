package enrichment

import (
	"context"
	"testing"

	"github.com/jayshiai/gnom/internal/types"
)

type mockEnricher struct {
	name    string
	result  map[string]any
	err     error
	called  int
}

func (m *mockEnricher) Name() string {
	return m.name
}

func (m *mockEnricher) Enrich(ctx context.Context, node types.Node, gctx types.GraphContext) (map[string]any, error) {
	m.called++
	if m.err != nil {
		return nil, m.err
	}
	if m.result == nil {
		return map[string]any{}, nil
	}
	return m.result, nil
}

func TestNewPipeline_Defaults(t *testing.T) {
	enricher := &mockEnricher{name: "test"}
	pipeline := NewPipeline(enricher, 0, 0, 0)

	if pipeline.minScore != 6 {
		t.Errorf("minScore = %d, want 6", pipeline.minScore)
	}
	if pipeline.concurrency != 1 {
		t.Errorf("concurrency = %d, want 1", pipeline.concurrency)
	}
}

func TestNewPipeline_CustomValues(t *testing.T) {
	enricher := &mockEnricher{name: "test"}
	pipeline := NewPipeline(enricher, 8, 4, 8000)

	if pipeline.minScore != 8 {
		t.Errorf("minScore = %d, want 8", pipeline.minScore)
	}
	if pipeline.concurrency != 4 {
		t.Errorf("concurrency = %d, want 4", pipeline.concurrency)
	}
	if pipeline.builder.defaultBudget != 8000 {
		t.Errorf("defaultBudget = %d, want 8000", pipeline.builder.defaultBudget)
	}
}

func TestPipeline_Run_NoQualifyingNodes(t *testing.T) {
	enricher := &mockEnricher{name: "test"}
	pipeline := NewPipeline(enricher, 6, 1, 4000)

	graph := &types.Graph{
		Nodes: map[string]types.Node{
			"low-score": {
				RawNode:       types.RawNode{ID: "low-score"},
				HeuristicScore: 3,
			},
		},
	}

	enrichments, errors, err := pipeline.Run(context.Background(), graph)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if len(enrichments) != 0 {
		t.Errorf("len(enrichments) = %d, want 0", len(enrichments))
	}
	if len(errors) != 0 {
		t.Errorf("len(errors) = %d, want 0", len(errors))
	}
	if enricher.called != 0 {
		t.Errorf("enricher called %d times, want 0", enricher.called)
	}
}

func TestPipeline_Run_SingleEnricher(t *testing.T) {
	enricher := &mockEnricher{
		name:   "test",
		result: map[string]any{"why_exists": "test reason"},
	}
	pipeline := NewPipeline(enricher, 6, 1, 4000)

	graph := &types.Graph{
		Nodes: map[string]types.Node{
			"high-score": {
				RawNode:       types.RawNode{ID: "high-score", Name: "TestFunc", Source: "func TestFunc() {}"},
				HeuristicScore: 8,
			},
		},
	}

	enrichments, _, err := pipeline.Run(context.Background(), graph)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if len(enrichments) != 1 {
		t.Fatalf("len(enrichments) = %d, want 1", len(enrichments))
	}

	enrichment := enrichments["high-score"]
	if enrichment["why_exists"] != "test reason" {
		t.Errorf("why_exists = %v, want 'test reason'", enrichment["why_exists"])
	}
	if enrichment["_enricher"] != "test" {
		t.Errorf("_enricher = %v, want 'test'", enrichment["_enricher"])
	}
	if enricher.called != 1 {
		t.Errorf("enricher called %d times, want 1", enricher.called)
	}
}

func TestPipeline_Run_MultipleNodes(t *testing.T) {
	enricher := &mockEnricher{
		name:   "test",
		result: map[string]any{"enriched": true},
	}
	pipeline := NewPipeline(enricher, 5, 2, 4000)

	graph := &types.Graph{
		Nodes: map[string]types.Node{
			"a": {RawNode: types.RawNode{ID: "a", Source: "func A() {}"}, HeuristicScore: 7},
			"b": {RawNode: types.RawNode{ID: "b", Source: "func B() {}"}, HeuristicScore: 8},
			"c": {RawNode: types.RawNode{ID: "c", Source: "func C() {}"}, HeuristicScore: 3},
		},
	}

	enrichments, _, err := pipeline.Run(context.Background(), graph)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if len(enrichments) != 2 {
		t.Errorf("len(enrichments) = %d, want 2 (nodes a and b)", len(enrichments))
	}

	if enricher.called != 2 {
		t.Errorf("enricher called %d times, want 2", enricher.called)
	}
}

func TestPipeline_Run_EnricherError(t *testing.T) {
	enricher := &mockEnricher{
		name: "test",
		err:  context.Canceled,
	}
	pipeline := NewPipeline(enricher, 5, 1, 4000)

	graph := &types.Graph{
		Nodes: map[string]types.Node{
			"node": {RawNode: types.RawNode{ID: "node", Source: "test"}, HeuristicScore: 7},
		},
	}

	enrichments, errors, err := pipeline.Run(context.Background(), graph)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if len(enrichments) != 0 {
		t.Errorf("len(enrichments) = %d, want 0", len(enrichments))
	}
	if len(errors) != 1 {
		t.Errorf("len(errors) = %d, want 1", len(errors))
	}
}

func TestPipeline_GetQualifyingNodes(t *testing.T) {
	pipeline := NewPipeline(&mockEnricher{}, 6, 1, 4000)

	graph := &types.Graph{
		Nodes: map[string]types.Node{
			"high1":   {HeuristicScore: 8},
			"high2":   {HeuristicScore: 6},
			"low":     {HeuristicScore: 3},
			"lowest":  {HeuristicScore: 1},
		},
	}

	nodes := pipeline.getQualifyingNodes(graph)

	if len(nodes) != 2 {
		t.Errorf("len(nodes) = %d, want 2", len(nodes))
	}
}

func TestPipeline_EnrichNode_Success(t *testing.T) {
	enricher := &mockEnricher{
		name:   "test",
		result: map[string]any{"data": "value"},
	}
	pipeline := NewPipeline(enricher, 5, 1, 4000)

	node := types.Node{
		RawNode: types.RawNode{ID: "test", Source: "func test() {}"},
	}
	graph := &types.Graph{Nodes: map[string]types.Node{"test": node}}

	result, err := pipeline.enrichNode(context.Background(), node, graph)

	if err.NodeID != "" {
		t.Errorf("unexpected error: %+v", err)
	}
	if result["data"] != "value" {
		t.Errorf("result[data] = %v, want 'value'", result["data"])
	}
	if result["_enricher"] != "test" {
		t.Errorf("_enricher = %v, want 'test'", result["_enricher"])
	}
}

func TestPipeline_EnrichNode_Error(t *testing.T) {
	enricher := &mockEnricher{
		name: "test",
		err:  context.Canceled,
	}
	pipeline := NewPipeline(enricher, 5, 1, 4000)

	node := types.Node{
		RawNode: types.RawNode{ID: "test", Source: "func test() {}"},
	}
	graph := &types.Graph{Nodes: map[string]types.Node{"test": node}}

	result, err := pipeline.enrichNode(context.Background(), node, graph)

	if err.NodeID == "" {
		t.Error("expected error with NodeID")
	}
	if err.Enricher != "test" {
		t.Errorf("err.Enricher = %q, want 'test'", err.Enricher)
	}
	if result != nil {
		t.Errorf("result = %v, want nil", result)
	}
}
