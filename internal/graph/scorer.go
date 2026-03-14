package graph

import (
	"github.com/jayshiai/gnom/internal/types"
)

type Scorer struct{}

func NewScorer() *Scorer {
	return &Scorer{}
}

func (s *Scorer) ScoreAll(graph *types.Graph) {
	for id, node := range graph.Nodes {
		node.HeuristicScore = s.Score(node, graph)
		graph.Nodes[id] = node
	}
}

func (s *Scorer) Score(node types.Node, graph *types.Graph) int {
	score := 3

	if node.LOC >= 15 && node.LOC <= 50 {
		score += 3
	}

	if node.FanIn >= 3 {
		score += 2
	}
	if node.FanIn >= 6 {
		score += 1
	}

	if node.Complexity >= 5 && node.Complexity <= 12 {
		score += 2
	}

	if s.isRecursive(node) {
		score += 1
	}

	if node.FanOut >= 3 && node.FanOut <= 8 {
		score += 1
	}

	if node.LOC < 5 {
		score -= 3
	}

	if node.LOC > 80 {
		score -= 2
	}

	if node.Complexity > 20 {
		score -= 2
	}

	if node.FanIn == 0 && node.FanOut == 0 {
		score -= 1
	}

	if score > 10 {
		score = 10
	}
	if score < 1 {
		score = 1
	}

	return score
}

func (s *Scorer) isRecursive(node types.Node) bool {
	for _, cs := range node.CallSites {
		if cs.CalleeName == node.Name {
			return true
		}
	}
	return false
}
