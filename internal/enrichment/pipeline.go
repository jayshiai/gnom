package enrichment

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/jayshiai/gnom/internal/interfaces"
	"github.com/jayshiai/gnom/internal/types"
)

type Pipeline struct {
	enricher    interfaces.Enricher
	minScore    int
	concurrency int
	builder     *ContextBuilder
}

func NewPipeline(enricher interfaces.Enricher, minScore, concurrency, tokenBudget int) *Pipeline {
	if concurrency <= 0 {
		concurrency = 1
	}
	if minScore <= 0 {
		minScore = 6
	}
	return &Pipeline{
		enricher:    enricher,
		minScore:    minScore,
		concurrency: concurrency,
		builder:     NewContextBuilder(tokenBudget),
	}
}

type enrichResult struct {
	nodeID     string
	enrichment map[string]any
	err        types.EnrichmentError
}

func (p *Pipeline) Run(ctx context.Context, graph *types.Graph) (map[string]map[string]any, []types.EnrichmentError, error) {
	enrichments := make(map[string]map[string]any)
	var errors []types.EnrichmentError
	var mu sync.Mutex

	qualifyingNodes := p.getQualifyingNodes(graph)
	total := len(qualifyingNodes)
	if total == 0 {
		return enrichments, errors, nil
	}

	logger := interfaces.ProgressLoggerFromContext(ctx)
	logger.ProgressWithInfo(0, total, fmt.Sprintf("(%d workers)", p.concurrency))

	nodeChan := make(chan types.Node, total)
	for _, node := range qualifyingNodes {
		nodeChan <- node
	}
	close(nodeChan)

	var completed atomic.Int64
	resultsChan := make(chan enrichResult, total)

	var wg sync.WaitGroup
	for i := 0; i < p.concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for node := range nodeChan {
				if ctx.Err() != nil {
					return
				}

				enrichment, enrichErr := p.enrichNode(ctx, node, graph)
				resultsChan <- enrichResult{
					nodeID:     node.ID,
					enrichment: enrichment,
					err:        enrichErr,
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	for res := range resultsChan {
		count := int(completed.Add(1))
		info := fmt.Sprintf("(%d workers)", p.concurrency)
		logger.ProgressWithInfo(count, total, info)
		mu.Lock()
		if res.err.NodeID != "" {
			errors = append(errors, res.err)
		} else if len(res.enrichment) > 0 {
			enrichments[res.nodeID] = res.enrichment
		}
		mu.Unlock()
	}

	return enrichments, errors, nil
}

func (p *Pipeline) getQualifyingNodes(graph *types.Graph) []types.Node {
	var nodes []types.Node
	for _, node := range graph.Nodes {
		if node.HeuristicScore >= p.minScore {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

func (p *Pipeline) enrichNode(ctx context.Context, node types.Node, graph *types.Graph) (map[string]any, types.EnrichmentError) {
	gctx := p.builder.Build(node, graph, 0)

	data, err := p.enricher.Enrich(ctx, node, gctx)
	if err != nil {
		return nil, types.EnrichmentError{
			NodeID:   node.ID,
			Enricher: p.enricher.Name(),
			Message:  err.Error(),
		}
	}

	data["_enricher"] = p.enricher.Name()
	return data, types.EnrichmentError{}
}
