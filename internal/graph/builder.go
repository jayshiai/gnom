package graph

import (
	"fmt"

	"github.com/jayshiai/gnom/internal/types"
)

type Builder struct{}

func NewBuilder() *Builder {
	return &Builder{}
}

func (b *Builder) Build(nodes []types.RawNode) (*types.Graph, error) {
	graph := &types.Graph{
		Nodes: make(map[string]types.Node),
		Edges: []types.Edge{},
		Meta: types.GraphMeta{
			Languages: make(map[string]int),
		},
	}

	seenIDs := make(map[string]bool)

	for _, raw := range nodes {
		if seenIDs[raw.ID] {
			return nil, fmt.Errorf("duplicate node ID: %s", raw.ID)
		}
		seenIDs[raw.ID] = true

		node := types.Node{
			RawNode:  raw,
			CalledBy: []string{},
			Calls:    []string{},
		}

		graph.Nodes[raw.ID] = node
		graph.Meta.Languages[raw.Language]++
	}

	graph.Meta.TotalNodes = len(graph.Nodes)

	return graph, nil
}

func (b *Builder) AddEdges(graph *types.Graph, edges []types.Edge) {
	graph.Edges = append(graph.Edges, edges...)
	graph.Meta.TotalEdges = len(graph.Edges)

	resolved := 0
	unresolved := 0
	for _, e := range edges {
		switch e.Resolution {
		case "resolved":
			resolved++
		case "unresolved":
			unresolved++
		}
	}
	graph.Meta.ResolvedEdges = resolved
	graph.Meta.UnresolvedEdges = unresolved
}
