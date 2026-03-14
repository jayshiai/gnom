package gnom

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/jayshiai/gnom/internal/enrichment"
	"github.com/jayshiai/gnom/internal/graph"
	"github.com/jayshiai/gnom/internal/ingestion"
	"github.com/jayshiai/gnom/internal/interfaces"
	"github.com/jayshiai/gnom/internal/output"
	"github.com/jayshiai/gnom/internal/parsing"
	"github.com/jayshiai/gnom/internal/types"
)

func runPipeline(ctx context.Context, cfg Config) (*Stats, error) {
	start := time.Now()
	logger := interfaces.ProgressLoggerFromContext(ctx)

	if cfg.RepoPath == "" {
		return nil, fmt.Errorf("RepoPath is required")
	}

	if cfg.MaxWorkers <= 0 {
		cfg.MaxWorkers = runtime.NumCPU()
	}

	logger.Stage("clone")
	cloneResult, err := ingestion.CloneOrResolve(ctx, cfg.RepoPath)
	if err != nil {
		logger.Fail(fmt.Sprintf("clone: %v", err))
		return nil, fmt.Errorf("clone or resolve repo: %w", err)
	}
	defer cloneResult.Cleanup()
	logger.Done()

	logger.Stage("walk")
	outputDir := ingestion.ResolveOutputDir(cfg.OutputDir, cloneResult.RepoName)

	registry, err := parsing.DefaultRegistry(cfg.MaxWorkers)
	if err != nil {
		return nil, fmt.Errorf("initialize parser registry: %w", err)
	}

	gitignoreMatchers, err := ingestion.LoadGitignores(cloneResult.LocalPath)
	if err != nil {
		return nil, fmt.Errorf("load gitignore: %w", err)
	}

	filterOpts := []ingestion.FilterOption{}
	if len(cfg.SkipPatterns) > 0 {
		filterOpts = append(filterOpts, ingestion.WithSkipPatterns(cfg.SkipPatterns))
	}
	if len(cfg.Languages) > 0 {
		filterOpts = append(filterOpts, ingestion.WithLanguages(cfg.Languages))
	}

	filter := ingestion.NewFilter(gitignoreMatchers, filterOpts...)

	walker := ingestion.NewWalker(cloneResult.LocalPath, filter)
	files, err := walker.Walk(ctx)
	if err != nil {
		logger.Fail(fmt.Sprintf("walk: %v", err))
		return nil, fmt.Errorf("walk repository: %w", err)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no files to analyze")
	}
	logger.Done()

	logger.Stage("parse")
	extractor := parsing.NewExtractor(registry)
	nodes, parseErrors := extractor.ExtractAll(ctx, files, cfg.MaxWorkers)

	if len(nodes) == 0 && len(parseErrors) > 0 {
		return nil, fmt.Errorf("all files failed to parse")
	}
	if len(parseErrors) > 0 {
		logger.Warn(fmt.Sprintf("%d files had parse errors", len(parseErrors)))
	}
	logger.Done()

	if cfg.Hooks != nil && cfg.Hooks.PostParse != nil {
		logger.Stage("post-parse hook")
		nodes, err = cfg.Hooks.PostParse(ctx, nodes)
		if err != nil {
			logger.Fail(fmt.Sprintf("post-parse hook: %v", err))
			return nil, fmt.Errorf("post-parse hook: %w", err)
		}
		logger.Done()
	}

	logger.Stage("build graph")
	builder := graph.NewBuilder()
	g, err := builder.Build(nodes)
	if err != nil {
		logger.Fail(fmt.Sprintf("build graph: %v", err))
		return nil, fmt.Errorf("build graph: %w", err)
	}
	logger.Done()

	logger.Stage("resolve")
	resolver := graph.NewResolver()
	resolver.Resolve(g)
	logger.Done()

	if cfg.Hooks != nil && cfg.Hooks.PostBuild != nil {
		logger.Stage("post-build hook")
		g, err = cfg.Hooks.PostBuild(ctx, g)
		if err != nil {
			logger.Fail(fmt.Sprintf("post-build hook: %v", err))
			return nil, fmt.Errorf("post-build hook: %w", err)
		}
		logger.Done()
	}

	logger.Stage("score")
	if cfg.Hooks != nil && cfg.Hooks.CustomScore != nil {
		for id, node := range g.Nodes {
			node.HeuristicScore = cfg.Hooks.CustomScore(ctx, node, g)
			g.Nodes[id] = node
		}
	} else {
		scorer := graph.NewScorer()
		scorer.ScoreAll(g)
	}
	logger.Done()

	var enrichments map[string]map[string]any
	var enrichmentErrors []types.EnrichmentError

	if cfg.Enrichment != nil && cfg.Enrichment.Provider != nil {
		logger.Stage("enrich")
		enrichments, enrichmentErrors, err = runEnrichment(ctx, cfg, g)
		if err != nil {
			logger.Fail(fmt.Sprintf("enrich: %v", err))
			return nil, fmt.Errorf("run enrichment: %w", err)
		}
		totalNodes := len(enrichments) + len(enrichmentErrors)
		summary := fmt.Sprintf("%d nodes: %d enriched, %d errors", totalNodes, len(enrichments), len(enrichmentErrors))
		logger.DoneWithSummary(summary)
	} else {
		enrichments = make(map[string]map[string]any)
	}

	logger.Stage("write output")
	writer := output.NewWriter(outputDir)
	stats := &types.Stats{
		FilesAnalyzed:    len(files),
		FilesSkipped:     0,
		NodesExtracted:   len(nodes),
		EdgesResolved:    g.Meta.ResolvedEdges,
		EdgesUnresolved:  g.Meta.UnresolvedEdges,
		NodesEnriched:    len(enrichments),
		ParseErrors:      parseErrors,
		EnrichmentErrors: enrichmentErrors,
		DurationSeconds:  time.Since(start).Seconds(),
	}

	g.Meta.RepoPath = cloneResult.LocalPath
	g.Meta.CommitHash = cloneResult.CommitHash

	if err := writer.Write(ctx, g, enrichments, stats, cfg.RepoPath, cloneResult.CommitHash); err != nil {
		logger.Fail(fmt.Sprintf("write: %v", err))
		return nil, fmt.Errorf("write output: %w", err)
	}
	logger.Done()

	return stats, nil
}

func runEnrichment(ctx context.Context, cfg Config, g *types.Graph) (map[string]map[string]any, []types.EnrichmentError, error) {
	ec := cfg.Enrichment

	enricher, err := NewPromptEnricher(ec.Provider, ec.PromptTemplate, ec.OutputSchema)
	if err != nil {
		return nil, nil, fmt.Errorf("create enricher: %w", err)
	}

	minScore := ec.MinScore
	if minScore <= 0 {
		minScore = DefaultMinScore
	}

	concurrency := ec.Concurrency
	if concurrency <= 0 {
		concurrency = DefaultConcurrency
	}

	tokenBudget := ec.TokenBudget
	if tokenBudget <= 0 {
		tokenBudget = DefaultTokenBudget
	}

	pipeline := enrichment.NewPipeline(enricher, minScore, concurrency, tokenBudget)
	return pipeline.Run(ctx, g)
}
