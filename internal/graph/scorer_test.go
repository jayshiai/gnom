package graph

import (
	"testing"

	"github.com/jayshiai/gnom/internal/types"
)

func TestScorer_BaselineScore(t *testing.T) {
	node := types.Node{
		RawNode: types.RawNode{
			LOC:        20,
			Complexity: 5,
			CallSites:  []types.CallSite{},
		},
		FanIn:  0,
		FanOut: 0,
	}

	scorer := NewScorer()
	graph := &types.Graph{Nodes: make(map[string]types.Node)}
	score := scorer.Score(node, graph)

	if score < 1 || score > 10 {
		t.Errorf("baseline score = %d, want 1-10", score)
	}
}

func TestScorer_LOCInRangeBoost(t *testing.T) {
	node := types.Node{
		RawNode: types.RawNode{
			LOC:        25,
			Complexity: 1,
		},
	}

	scorer := NewScorer()
	graph := &types.Graph{Nodes: make(map[string]types.Node)}
	score := scorer.Score(node, graph)

	if score < 3 {
		t.Errorf("LOC in range should boost score, got %d", score)
	}
}

func TestScorer_LOCTooShortPenalty(t *testing.T) {
	node := types.Node{
		RawNode: types.RawNode{
			LOC:        3,
			Complexity: 1,
		},
	}

	scorer := NewScorer()
	graph := &types.Graph{Nodes: make(map[string]types.Node)}
	score := scorer.Score(node, graph)

	if score > 5 {
		t.Errorf("short LOC should penalize score, got %d", score)
	}
}

func TestScorer_LOCTooLongPenalty(t *testing.T) {
	node := types.Node{
		RawNode: types.RawNode{
			LOC:        90,
			Complexity: 1,
		},
	}

	scorer := NewScorer()
	graph := &types.Graph{Nodes: make(map[string]types.Node)}
	score := scorer.Score(node, graph)

	if score > 6 {
		t.Errorf("long LOC should penalize score, got %d", score)
	}
}

func TestScorer_HighFanInBoost(t *testing.T) {
	node := types.Node{
		RawNode: types.RawNode{
			LOC:        20,
			Complexity: 5,
		},
		FanIn: 5,
	}

	scorer := NewScorer()
	graph := &types.Graph{Nodes: make(map[string]types.Node)}
	score := scorer.Score(node, graph)

	if score < 7 {
		t.Errorf("high fan-in should boost score, got %d", score)
	}
}

func TestScorer_ComplexityInRangeBoost(t *testing.T) {
	node := types.Node{
		RawNode: types.RawNode{
			LOC:        20,
			Complexity: 8,
		},
	}

	scorer := NewScorer()
	graph := &types.Graph{Nodes: make(map[string]types.Node)}
	score := scorer.Score(node, graph)

	if score < 5 {
		t.Errorf("complexity in range should boost score, got %d", score)
	}
}

func TestScorer_HighComplexityPenalty(t *testing.T) {
	node := types.Node{
		RawNode: types.RawNode{
			LOC:        20,
			Complexity: 25,
		},
	}

	scorer := NewScorer()
	graph := &types.Graph{Nodes: make(map[string]types.Node)}
	score := scorer.Score(node, graph)

	if score > 6 {
		t.Errorf("high complexity should penalize score, got %d", score)
	}
}

func TestScorer_RecursiveBoost(t *testing.T) {
	node := types.Node{
		RawNode: types.RawNode{
			Name:       "factorial",
			LOC:        20,
			Complexity: 3,
			CallSites: []types.CallSite{
				{CalleeName: "factorial"},
			},
		},
	}

	scorer := NewScorer()
	graph := &types.Graph{Nodes: make(map[string]types.Node)}
	score := scorer.Score(node, graph)

	if score < 4 {
		t.Errorf("recursive function should boost score, got %d", score)
	}
}

func TestScorer_ScoreClampedToTen(t *testing.T) {
	node := types.Node{
		RawNode: types.RawNode{
			LOC:        30,
			Complexity: 8,
			CallSites: []types.CallSite{
				{CalleeName: "self"},
			},
		},
		FanIn:  8,
		FanOut: 5,
	}

	scorer := NewScorer()
	graph := &types.Graph{Nodes: make(map[string]types.Node)}
	score := scorer.Score(node, graph)

	if score > 10 {
		t.Errorf("score should be clamped to 10, got %d", score)
	}
}

func TestScorer_ScoreClampedToOne(t *testing.T) {
	node := types.Node{
		RawNode: types.RawNode{
			LOC:        2,
			Complexity: 30,
		},
		FanIn:  0,
		FanOut: 0,
	}

	scorer := NewScorer()
	graph := &types.Graph{Nodes: make(map[string]types.Node)}
	score := scorer.Score(node, graph)

	if score < 1 {
		t.Errorf("score should be clamped to 1, got %d", score)
	}
}
