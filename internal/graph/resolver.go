package graph

import (
	"github.com/jayshiai/gnom/internal/types"
)

type Resolver struct{}

func NewResolver() *Resolver {
	return &Resolver{}
}

func (r *Resolver) Resolve(graph *types.Graph) {
	nameIndex := r.buildNameIndex(graph)

	for id, node := range graph.Nodes {
		for _, cs := range node.CallSites {
			edge := r.resolveCallSite(node.ID, cs, nameIndex, node.File)
			graph.Edges = append(graph.Edges, edge)
		}

		node.Calls = []string{}
		graph.Nodes[id] = node
	}

	r.computeFanInOut(graph)
}

type nameIndexEntry struct {
	id   string
	name string
	file string
}

func (r *Resolver) buildNameIndex(graph *types.Graph) map[string][]nameIndexEntry {
	index := make(map[string][]nameIndexEntry)

	for id, node := range graph.Nodes {
		entry := nameIndexEntry{
			id:   id,
			name: node.Name,
			file: node.File,
		}

		index[node.Name] = append(index[node.Name], entry)

		if node.Type == "method" && node.Signature != "" {
			qualified := r.extractQualifiedName(node)
			if qualified != "" && qualified != node.Name {
				index[qualified] = append(index[qualified], entry)
			}
		}
	}

	return index
}

func (r *Resolver) extractQualifiedName(node types.Node) string {
	return node.Name
}

func (r *Resolver) resolveCallSite(callerID string, cs types.CallSite, index map[string][]nameIndexEntry, callerFile string) types.Edge {
	edge := types.Edge{
		From:   callerID,
		To:     "",
		ToName: cs.CalleeName,
		Type:   "calls",
	}

	entries, ok := index[cs.CalleeName]
	if !ok || len(entries) == 0 {
		edge.Resolution = "unresolved"
		return edge
	}

	if len(entries) == 1 {
		edge.To = entries[0].id
		edge.Resolution = "resolved"
		return edge
	}

	candidates := r.disambiguate(entries, cs, callerFile)
	if len(candidates) == 1 {
		edge.To = candidates[0].id
		edge.Resolution = "resolved"
		return edge
	}

	if len(candidates) > 1 {
		edge.Resolution = "heuristic"
		edge.Ambiguous = make([]string, len(candidates))
		for i, c := range candidates {
			edge.Ambiguous[i] = c.id
		}
		if len(edge.Ambiguous) > 0 {
			edge.To = edge.Ambiguous[0]
		}
		return edge
	}

	edge.Resolution = "unresolved"
	return edge
}

func (r *Resolver) disambiguate(entries []nameIndexEntry, cs types.CallSite, callerFile string) []nameIndexEntry {
	if cs.CalleeReceiver != "" {
		var matched []nameIndexEntry
		for _, e := range entries {
			matched = append(matched, e)
		}
		if len(matched) > 0 {
			return matched
		}
	}

	sameFile := make([]nameIndexEntry, 0)
	for _, e := range entries {
		if e.file == callerFile {
			sameFile = append(sameFile, e)
		}
	}
	if len(sameFile) > 0 {
		return sameFile
	}

	return entries
}

func (r *Resolver) computeFanInOut(graph *types.Graph) {
	calledBy := make(map[string][]string)
	calls := make(map[string][]string)

	for _, edge := range graph.Edges {
		if edge.To != "" {
			calledBy[edge.To] = append(calledBy[edge.To], edge.From)
			calls[edge.From] = append(calls[edge.From], edge.To)
		}
	}

	for id, node := range graph.Nodes {
		node.CalledBy = uniqueStrings(calledBy[id])
		node.Calls = uniqueStrings(calls[id])
		node.FanIn = len(node.CalledBy)
		node.FanOut = len(node.Calls)
		graph.Nodes[id] = node
	}
}

func uniqueStrings(s []string) []string {
	if len(s) == 0 {
		return []string{}
	}
	seen := make(map[string]bool)
	result := make([]string, 0, len(s))
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
