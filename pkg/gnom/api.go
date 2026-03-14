package gnom

import (
	"context"

	"github.com/jayshiai/gnom/internal/interfaces"
	"github.com/jayshiai/gnom/internal/types"
)

const Version = "0.1.0"

type Config struct {
	RepoPath     string
	OutputDir    string
	Languages    []string
	SkipPatterns []string
	MaxWorkers   int
	Incremental  bool
	Enrichment   *EnrichmentConfig
	Hooks        *HookConfig
}

type EnrichmentConfig struct {
	Provider       LLMClient
	MinScore       int
	Concurrency    int
	TokenBudget    int
	PromptTemplate string
	OutputSchema   *OutputValidation
}

type HookConfig struct {
	PostParse   PostParseHook
	PostBuild   PostBuildHook
	CustomScore CustomScoreHook
	Concurrency HookConcurrencyConfig
}

type HookConcurrencyConfig struct {
	PostParse   int
	PostBuild   int
	PostEnrich  int
}

type PostParseHook func(ctx context.Context, nodes []RawNode) ([]RawNode, error)
type PostBuildHook func(ctx context.Context, g *Graph) (*Graph, error)
type CustomScoreHook func(ctx context.Context, node Node, g *Graph) int

type LLMClient = interfaces.LLMClient
type Enricher = interfaces.Enricher
type LanguageParser = interfaces.LanguageParser

type FileRecord = types.FileRecord
type RawNode = types.RawNode
type CallSite = types.CallSite
type Node = types.Node
type Edge = types.Edge
type GraphMeta = types.GraphMeta
type Graph = types.Graph
type GraphContext = types.GraphContext
type ContractParam = types.ContractParam
type ParseError = types.ParseError
type EnrichmentError = types.EnrichmentError
type Stats = types.Stats

func Run(ctx context.Context, cfg Config) (*Stats, error) {
	return runPipeline(ctx, cfg)
}