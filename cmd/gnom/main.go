package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"text/tabwriter"
	"github.com/jayshiai/gnom/internal/enrichment/llm"
	"github.com/jayshiai/gnom/internal/hooks"
	"github.com/jayshiai/gnom/pkg/gnom"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile      string
	outputDir    string
	languages    []string
	skipPatterns []string
	maxWorkers   int
	incremental  bool
	enrich       bool
	provider     string
	apiKey       string
	model        string
	minScore     int
	concurrency  int
	tokenBudget  int
	verbose      bool
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "gnom",
	Short: "Code intelligence engine for Git repositories",
	Long: `gnom is a standalone code intelligence engine that analyzes Git repositories
and produces a structured, portable output directory containing a complete graph
of the codebase's structure and optional LLM-generated semantic enrichments.`,
}

var analyzeCmd = &cobra.Command{
	Use:   "analyze <repo-path-or-url>",
	Short: "Analyze a repository and generate gnom output",
	Args:  cobra.ExactArgs(1),
	Run:   runAnalyze,
}

var queryCmd = &cobra.Command{
	Use:   "query <gnom-dir>",
	Short: "Query an existing gnom output directory",
	Args:  cobra.ExactArgs(1),
	Run:   runQuery,
}

func init() {
	rootCmd.AddCommand(analyzeCmd)
	rootCmd.AddCommand(queryCmd)

	analyzeCmd.Flags().StringVarP(&cfgFile, "config", "c", "", "Config file (JSON)")
	analyzeCmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory (default: ./gnom/<reponame>)")
	analyzeCmd.Flags().StringSliceVarP(&languages, "languages", "l", nil, "Languages to include (default: auto-detect)")
	analyzeCmd.Flags().StringSliceVar(&skipPatterns, "skip", nil, "Additional glob patterns to skip")
	analyzeCmd.Flags().IntVarP(&maxWorkers, "workers", "w", 0, "Parallel workers (default: CPU count)")
	analyzeCmd.Flags().BoolVar(&incremental, "incremental", false, "Skip re-parsing unchanged files")
	analyzeCmd.Flags().BoolVar(&enrich, "enrich", false, "Run LLM enrichment pipeline")
	analyzeCmd.Flags().StringVar(&provider, "provider", "anthropic", "LLM provider: anthropic | openai")
	analyzeCmd.Flags().StringVar(&apiKey, "api-key", "", "LLM API key (or via GNOM_API_KEY)")
	analyzeCmd.Flags().StringVar(&model, "model", "", "LLM model string (or via GNOM_MODEL)")
	analyzeCmd.Flags().IntVar(&minScore, "min-score", 6, "Minimum heuristic score to enrich")
	analyzeCmd.Flags().IntVar(&concurrency, "concurrency", 1, "Parallel enrichment calls")
	analyzeCmd.Flags().IntVar(&tokenBudget, "token-budget", 4000, "Max tokens per context window")
	analyzeCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Debug logging to stderr")

	queryCmd.Flags().StringVar(&nodeID, "node", "", "Show full record for a node by name or ID")
	queryCmd.Flags().IntVar(&topInterest, "top-interest", 0, "List top N nodes by interest score")
	queryCmd.Flags().StringVar(&role, "role", "", "Filter nodes by architectural_role")
	queryCmd.Flags().StringVar(&language, "language", "", "Filter nodes by language")
	queryCmd.Flags().IntVar(&queryMinScore, "min-score", 0, "Filter nodes by minimum heuristic score")
	queryCmd.Flags().StringVar(&format, "format", "table", "Output format: table | json")

	viper.SetEnvPrefix("gnom")
	viper.AutomaticEnv()
}

var (
	nodeID        string
	topInterest   int
	role          string
	language      string
	queryMinScore int
	format        string
)

func runAnalyze(cmd *cobra.Command, args []string) {
	ctx, cancel := signalAwareContext()
	defer cancel()

	ctx = gnom.WithLogger(ctx, gnom.NewDefaultLogger())

	repoPath := args[0]

	cfg := gnom.Config{
		RepoPath:     repoPath,
		OutputDir:    outputDir,
		Languages:    languages,
		SkipPatterns: skipPatterns,
		MaxWorkers:   maxWorkers,
		Incremental:  incremental,
	}

	fileCfg, err := gnom.LoadConfigWithAutoDetect(cfgFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	if fileCfg != nil {
		cfg = mergeConfig(cfg, fileCfg)
	}

	if enrich {
		if maxWorkers <= 0 {
			maxWorkers = runtime.NumCPU()
		}

		apiKeyVal := apiKey
		if apiKeyVal == "" {
			apiKeyVal = viper.GetString("api_key")
		}

		modelVal := model
		if modelVal == "" {
			modelVal = viper.GetString("model")
		}

		cfg.Enrichment = &gnom.EnrichmentConfig{
			Provider:    llm.NewClient(provider, apiKeyVal, modelVal, ""),
			MinScore:    minScore,
			Concurrency: concurrency,
			TokenBudget: tokenBudget,
		}
	}

	stats, err := gnom.Run(ctx, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Analysis complete:\n")
	fmt.Printf("  Files analyzed: %d\n", stats.FilesAnalyzed)
	fmt.Printf("  Nodes extracted: %d\n", stats.NodesExtracted)
	fmt.Printf("  Edges resolved: %d\n", stats.EdgesResolved)
	fmt.Printf("  Edges unresolved: %d\n", stats.EdgesUnresolved)
	if stats.NodesEnriched > 0 {
		fmt.Printf("  Nodes enriched: %d\n", stats.NodesEnriched)
	}
	fmt.Printf("  Duration: %.2fs\n", stats.DurationSeconds)

	if len(stats.ParseErrors) > 0 {
		fmt.Printf("\nParse errors (%d):\n", len(stats.ParseErrors))
		for _, e := range stats.ParseErrors {
			fmt.Printf("  - %s: %s\n", e.File, e.Message)
		}
	}

	if len(stats.EnrichmentErrors) > 0 {
		fmt.Printf("\nEnrichment errors: %d (see gnom/enrichment_errors.json)\n", len(stats.EnrichmentErrors))
	}
}

func mergeConfig(cliCfg gnom.Config, fileCfg *gnom.FileConfig) gnom.Config {
	if cliCfg.OutputDir == "" && fileCfg.OutputDir != "" {
		cliCfg.OutputDir = fileCfg.OutputDir
	}
	if len(cliCfg.Languages) == 0 && len(fileCfg.Languages) > 0 {
		cliCfg.Languages = fileCfg.Languages
	}
	if len(cliCfg.SkipPatterns) == 0 && len(fileCfg.SkipPatterns) > 0 {
		cliCfg.SkipPatterns = fileCfg.SkipPatterns
	}
	if cliCfg.MaxWorkers == 0 && fileCfg.MaxWorkers > 0 {
		cliCfg.MaxWorkers = fileCfg.MaxWorkers
	}
	if !cliCfg.Incremental && fileCfg.Incremental {
		cliCfg.Incremental = fileCfg.Incremental
	}

	if fileCfg.Enrichment != nil && fileCfg.Enrichment.Enabled {
		apiKeyVal := fileCfg.Enrichment.APIKey
		if apiKeyVal == "" {
			apiKeyVal = viper.GetString("api_key")
		}

		modelVal := fileCfg.Enrichment.Model
		if modelVal == "" {
			modelVal = viper.GetString("model")
		}

		cliCfg.Enrichment = &gnom.EnrichmentConfig{
			Provider:       llm.NewClient(fileCfg.Enrichment.Provider, apiKeyVal, modelVal, fileCfg.Enrichment.LLMBaseURL),
			MinScore:       fileCfg.Enrichment.MinScore,
			Concurrency:    fileCfg.Enrichment.Concurrency,
			TokenBudget:    fileCfg.Enrichment.TokenBudget,
			PromptTemplate: fileCfg.Enrichment.PromptTemplate,
			OutputSchema:   fileCfg.Enrichment.OutputValidation,
		}
	}

	if fileCfg.Hooks != nil {
		cliCfg.Hooks = &gnom.HookConfig{
			Concurrency: gnom.HookConcurrencyConfig{
				PostParse:   fileCfg.Hooks.Concurrency.PostParse,
				PostBuild:   fileCfg.Hooks.Concurrency.PostBuild,
				PostEnrich:  fileCfg.Hooks.Concurrency.PostEnrich,
			},
		}

		if fileCfg.Hooks.PostParse != nil {
			cliCfg.Hooks.PostParse = createPostParseHook(fileCfg.Hooks.PostParse)
		}
		if fileCfg.Hooks.PostBuild != nil {
			cliCfg.Hooks.PostBuild = createPostBuildHook(fileCfg.Hooks.PostBuild)
		}
		if fileCfg.Hooks.CustomScore != nil {
			cliCfg.Hooks.CustomScore = createCustomScoreHook(fileCfg.Hooks.CustomScore)
		}
	}

	return cliCfg
}

func createPostParseHook(hd *gnom.HookDefinition) gnom.PostParseHook {
	if hd.Type == "external" {
		return func(ctx context.Context, nodes []gnom.RawNode) ([]gnom.RawNode, error) {
			hookNodes := rawNodesToHookNodes(nodes)
			extHook := hooks.NewExternalHook(hd.Command, hd.Args, hd.TimeoutDuration())
			result, err := hooks.ExecutePostParseHook(ctx, extHook, hookNodes)
			if err != nil {
				return nil, err
			}
			return hookNodesToRawNodes(result), nil
		}
	}
	return nil
}

func createPostBuildHook(hd *gnom.HookDefinition) gnom.PostBuildHook {
	return nil
}

func createCustomScoreHook(hd *gnom.HookDefinition) gnom.CustomScoreHook {
	if hd.Type == "external" {
		return func(ctx context.Context, node gnom.Node, g *gnom.Graph) int {
			extHook := hooks.NewExternalHook(hd.Command, hd.Args, hd.TimeoutDuration())
			hookNode := nodeToHookNode(node)
			hookGraph := graphToHookGraph(g)
			score, err := hooks.ExecuteScoreHook(ctx, extHook, hookNode, hookGraph)
			if err != nil {
				return 3
			}
			return score
		}
	}
	return nil
}

func rawNodesToHookNodes(nodes []gnom.RawNode) []hooks.NodeData {
	result := make([]hooks.NodeData, len(nodes))
	for i, n := range nodes {
		result[i] = hooks.NodeData{
			ID:         n.ID,
			Type:       n.Type,
			Name:       n.Name,
			File:       n.File,
			LineStart:  n.LineStart,
			LineEnd:    n.LineEnd,
			Signature:  n.Signature,
			Source:     n.Source,
			Language:   n.Language,
			Complexity: n.Complexity,
			LOC:        n.LOC,
		}
		for _, cs := range n.CallSites {
			result[i].CallSites = append(result[i].CallSites, hooks.CallSite{
				CalleeName:     cs.CalleeName,
				CalleeReceiver: cs.CalleeReceiver,
				Line:           cs.Line,
			})
		}
	}
	return result
}

func hookNodesToRawNodes(nodes []hooks.NodeData) []gnom.RawNode {
	result := make([]gnom.RawNode, len(nodes))
	for i, n := range nodes {
		result[i] = gnom.RawNode{
			ID:         n.ID,
			Type:       n.Type,
			Name:       n.Name,
			File:       n.File,
			LineStart:  n.LineStart,
			LineEnd:    n.LineEnd,
			Signature:  n.Signature,
			Source:     n.Source,
			Language:   n.Language,
			Complexity: n.Complexity,
			LOC:        n.LOC,
		}
		for _, cs := range n.CallSites {
			result[i].CallSites = append(result[i].CallSites, gnom.CallSite{
				CalleeName:     cs.CalleeName,
				CalleeReceiver: cs.CalleeReceiver,
				Line:           cs.Line,
			})
		}
	}
	return result
}

func nodeToHookNode(n gnom.Node) hooks.NodeData {
	return hooks.NodeData{
		ID:          n.ID,
		Type:        n.Type,
		Name:        n.Name,
		File:        n.File,
		LineStart:   n.LineStart,
		LineEnd:     n.LineEnd,
		Signature:   n.Signature,
		Source:      n.Source,
		Language:    n.Language,
		Complexity:  n.Complexity,
		LOC:         n.LOC,
		CalledBy:    n.CalledBy,
		Calls:       n.Calls,
		FanIn:       n.FanIn,
		FanOut:      n.FanOut,
	}
}

func graphToHookGraph(g *gnom.Graph) hooks.GraphData {
	nodes := make(map[string]hooks.NodeData)
	for id, n := range g.Nodes {
		nodes[id] = nodeToHookNode(n)
	}

	edges := make([]hooks.EdgeData, len(g.Edges))
	for i, e := range g.Edges {
		edges[i] = hooks.EdgeData{
			From:       e.From,
			To:         e.To,
			ToName:     e.ToName,
			Type:       e.Type,
			Resolution: e.Resolution,
			Ambiguous:  e.Ambiguous,
		}
	}

	return hooks.GraphData{
		Nodes: nodes,
		Edges: edges,
		Meta: hooks.MetaData{
			RepoPath:        g.Meta.RepoPath,
			CommitHash:      g.Meta.CommitHash,
			Languages:       g.Meta.Languages,
			TotalNodes:      g.Meta.TotalNodes,
			TotalEdges:      g.Meta.TotalEdges,
			ResolvedEdges:   g.Meta.ResolvedEdges,
			UnresolvedEdges: g.Meta.UnresolvedEdges,
		},
	}
}

func runQuery(cmd *cobra.Command, args []string) {
	ctx, cancel := signalAwareContext()
	defer cancel()

	gnomDir := args[0]

	opts := gnom.QueryOptions{
		NodeID:     nodeID,
		TopInterest: topInterest,
		Role:       role,
		Language:   language,
		MinScore:   queryMinScore,
	}

	result, err := gnom.Query(ctx, gnomDir, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if len(result.Nodes) == 0 {
		fmt.Fprintln(os.Stderr, "No matching nodes found")
		return
	}

	if nodeID != "" && len(result.Nodes) == 1 {
		printNodeDetail(result.Nodes[0], format)
		return
	}

	printNodesTable(result.Nodes, format)
}

func printNodeDetail(n gnom.NodeResult, format string) {
	if format == "json" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(n)
		return
	}

	fmt.Printf("ID:             %s\n", n.ID)
	fmt.Printf("Name:           %s\n", n.Name)
	fmt.Printf("Type:           %s\n", n.Type)
	fmt.Printf("File:           %s:%d-%d\n", n.File, n.LineStart, n.LineEnd)
	fmt.Printf("Language:       %s\n", n.Language)
	fmt.Printf("HeuristicScore: %d\n", n.HeuristicScore)
	fmt.Printf("Complexity:     %d\n", n.Complexity)
	fmt.Printf("LOC:            %d\n", n.LOC)
	fmt.Printf("FanIn:          %d\n", n.FanIn)
	fmt.Printf("FanOut:         %d\n", n.FanOut)
	fmt.Printf("\nSignature:\n%s\n", n.Signature)

	if len(n.CalledBy) > 0 {
		fmt.Printf("\nCalled By (%d):\n", len(n.CalledBy))
		for _, id := range n.CalledBy {
			fmt.Printf("  - %s\n", id)
		}
	}

	if len(n.Calls) > 0 {
		fmt.Printf("\nCalls (%d):\n", len(n.Calls))
		for _, id := range n.Calls {
			fmt.Printf("  - %s\n", id)
		}
	}

	if n.Enrichment != nil {
		fmt.Printf("\nEnrichment:\n")
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(n.Enrichment.Data)
	}
}

func printNodesTable(nodes []gnom.NodeResult, format string) {
	if format == "json" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(nodes)
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tTYPE\tFILE\tLINE\tSCORE\tLANGUAGE")

	for _, n := range nodes {
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%d\t%s\n",
			n.Name,
			n.Type,
			n.File,
			n.LineStart,
			n.HeuristicScore,
			n.Language,
		)
	}

	w.Flush()
}

func signalAwareContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		cancel()
	}()

	return ctx, cancel
}