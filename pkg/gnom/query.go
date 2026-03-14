package gnom

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/jayshiai/gnom/internal/output"
)

type QueryOptions struct {
	NodeID     string
	TopInterest int
	Role       string
	Language   string
	MinScore   int
}

type QueryResult struct {
	Nodes       []NodeResult
	Manifest    *output.Manifest
	Enrichments map[string]*output.EnrichmentFile
}

type NodeResult struct {
	ID             string
	Type           string
	Name           string
	File           string
	LineStart      int
	LineEnd        int
	Signature      string
	Language       string
	Complexity     int
	LOC            int
	CalledBy       []string
	Calls          []string
	FanIn          int
	FanOut         int
	HeuristicScore int
	Enrichment     *output.EnrichmentFile
}

func Query(ctx context.Context, gnomDir string, opts QueryOptions) (*QueryResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	manifest, err := output.ReadManifest(gnomDir)
	if err != nil {
		return nil, fmt.Errorf("load manifest: %w", err)
	}

	graph, err := output.ReadGraph(gnomDir)
	if err != nil {
		return nil, fmt.Errorf("load graph: %w", err)
	}

	enrichments, err := output.ReadAllEnrichments(gnomDir)
	if err != nil {
		enrichments = nil
	}

	var nodes []NodeResult
	for _, n := range graph.Nodes {
		node := NodeResult{
			ID:             n.ID,
			Type:           n.Type,
			Name:           n.Name,
			File:           n.File,
			LineStart:      n.LineStart,
			LineEnd:        n.LineEnd,
			Signature:      n.Signature,
			Language:       n.Language,
			Complexity:     n.Complexity,
			LOC:            n.LOC,
			CalledBy:       n.CalledBy,
			Calls:          n.Calls,
			FanIn:          n.FanIn,
			FanOut:         n.FanOut,
			HeuristicScore: n.HeuristicScore,
		}

		if enrichments != nil {
			node.Enrichment = enrichments[n.ID]
		}

		nodes = append(nodes, node)
	}

	nodes = applyFilters(nodes, opts, manifest.Index)

	if opts.TopInterest > 0 && opts.TopInterest < len(nodes) {
		sort.Slice(nodes, func(i, j int) bool {
			return nodes[i].HeuristicScore > nodes[j].HeuristicScore
		})
		nodes = nodes[:opts.TopInterest]
	}

	return &QueryResult{
		Nodes:       nodes,
		Manifest:    manifest,
		Enrichments: enrichments,
	}, nil
}

func applyFilters(nodes []NodeResult, opts QueryOptions, index map[string]output.IndexEntry) []NodeResult {
	var result []NodeResult

	for _, n := range nodes {
		if opts.NodeID != "" {
			if n.ID != opts.NodeID && !matchesNameOrID(opts.NodeID, n, index) {
				continue
			}
		}

		if opts.Language != "" && n.Language != opts.Language {
			continue
		}

		if opts.MinScore > 0 && n.HeuristicScore < opts.MinScore {
			continue
		}

		if opts.Role != "" {
			if n.Enrichment == nil {
				continue
			}
			if !hasRole(n.Enrichment, opts.Role) {
				continue
			}
		}

		result = append(result, n)
	}

	return result
}

func matchesNameOrID(query string, n NodeResult, index map[string]output.IndexEntry) bool {
	if strings.EqualFold(n.Name, query) {
		return true
	}

	for id, entry := range index {
		if strings.EqualFold(entry.Name, query) && id == n.ID {
			return true
		}
	}

	return false
}

func hasRole(ef *output.EnrichmentFile, role string) bool {
	if ef == nil || ef.Data == nil {
		return false
	}

	if r, ok := ef.Data["architectural_role"].(string); ok {
		return strings.EqualFold(r, role)
	}

	if roles, ok := ef.Data["roles"].([]any); ok {
		for _, r := range roles {
			if rs, ok := r.(string); ok && strings.EqualFold(rs, role) {
				return true
			}
		}
	}

	return false
}
