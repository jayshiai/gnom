package output

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jayshiai/gnom/internal/types"
)

const (
	OutputDirName            = ".gnom"
	ManifestFileName         = "manifest.json"
	GraphFileName            = "graph.json"
	EnrichmentsDir           = "enrichments"
	EnrichmentErrorsFileName = "enrichment_errors.json"
	Version                  = "0.1.0"
)

type Writer struct {
	outputDir string
}

func NewWriter(outputDir string) *Writer {
	return &Writer{outputDir: outputDir}
}

func (w *Writer) Write(ctx context.Context, graph *types.Graph, enrichments map[string]map[string]any, stats *types.Stats, repoPath, commitHash string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := os.MkdirAll(w.outputDir, 0755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	enrichmentsDir := filepath.Join(w.outputDir, EnrichmentsDir)
	if len(enrichments) > 0 {
		if err := os.MkdirAll(enrichmentsDir, 0755); err != nil {
			return fmt.Errorf("create enrichments directory: %w", err)
		}
	}

	graphJSON := w.convertGraph(graph)
	if err := w.writeJSONFile(filepath.Join(w.outputDir, GraphFileName), graphJSON); err != nil {
		return fmt.Errorf("write graph.json: %w", err)
	}

	for nodeID, data := range enrichments {
		ef := EnrichmentFile{
			NodeID:       nodeID,
			EnrichersRun: extractEnricherNames(data),
			Data:         data,
		}
		filename := fmt.Sprintf("%s.json", nodeID)
		if err := w.writeJSONFile(filepath.Join(enrichmentsDir, filename), ef); err != nil {
			return fmt.Errorf("write enrichment %s: %w", nodeID, err)
		}
	}

	if len(stats.EnrichmentErrors) > 0 {
		errFile := EnrichmentErrorsJSON{
			Count:  len(stats.EnrichmentErrors),
			Errors: stats.EnrichmentErrors,
		}
		if err := w.writeJSONFile(filepath.Join(w.outputDir, EnrichmentErrorsFileName), errFile); err != nil {
			return fmt.Errorf("write enrichment_errors.json: %w", err)
		}
	}

	manifest := w.buildManifest(graph, stats, repoPath, commitHash)
	if err := w.writeJSONFile(filepath.Join(w.outputDir, ManifestFileName), manifest); err != nil {
		return fmt.Errorf("write manifest.json: %w", err)
	}

	return nil
}

func (w *Writer) writeJSONFile(path string, data any) error {
	tmpPath := path + ".tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		os.Remove(tmpPath)
		return err
	}

	if err := f.Sync(); err != nil {
		os.Remove(tmpPath)
		return err
	}

	return os.Rename(tmpPath, path)
}

func (w *Writer) convertGraph(graph *types.Graph) *GraphJSON {
	nodes := make([]NodeJSON, 0, len(graph.Nodes))
	for _, n := range graph.Nodes {
		nodes = append(nodes, NodeJSON{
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
		})
	}

	edges := make([]EdgeJSON, 0, len(graph.Edges))
	for _, e := range graph.Edges {
		edges = append(edges, EdgeJSON{
			From:       e.From,
			To:         e.To,
			ToName:     e.ToName,
			Type:       e.Type,
			Resolution: e.Resolution,
			Ambiguous:  e.Ambiguous,
		})
	}

	return &GraphJSON{
		Nodes: nodes,
		Edges: edges,
		Meta: MetaJSON{
			RepoPath:        graph.Meta.RepoPath,
			CommitHash:      graph.Meta.CommitHash,
			Languages:       graph.Meta.Languages,
			TotalNodes:      graph.Meta.TotalNodes,
			TotalEdges:      graph.Meta.TotalEdges,
			ResolvedEdges:   graph.Meta.ResolvedEdges,
			UnresolvedEdges: graph.Meta.UnresolvedEdges,
		},
	}
}

func (w *Writer) buildManifest(graph *types.Graph, stats *types.Stats, repoPath, commitHash string) *Manifest {
	languages := make([]string, 0, len(graph.Meta.Languages))
	for lang := range graph.Meta.Languages {
		languages = append(languages, lang)
	}

	index := make(map[string]IndexEntry)
	for _, n := range graph.Nodes {
		index[n.ID] = IndexEntry{
			Name:      n.Name,
			File:      n.File,
			LineStart: n.LineStart,
		}
	}

	return &Manifest{
		Repo:        repoPath,
		Commit:      commitHash,
		AnalyzedAt:  time.Now().UTC().Format(time.RFC3339),
		GnomVersion: Version,
		Languages:   languages,
		Stats: StatsJSON{
			FilesAnalyzed:   stats.FilesAnalyzed,
			FilesSkipped:    stats.FilesSkipped,
			NodesExtracted:  stats.NodesExtracted,
			EdgesResolved:   stats.EdgesResolved,
			EdgesUnresolved: stats.EdgesUnresolved,
			NodesEnriched:   stats.NodesEnriched,
			DurationSeconds: stats.DurationSeconds,
		},
		Index: index,
	}
}

func ComputeFileHash(content []byte) string {
	h := sha256.Sum256(content)
	return hex.EncodeToString(h[:])
}

func extractEnricherNames(data map[string]any) []string {
	names := make([]string, 0)
	if enrichers, ok := data["_enrichers_run"].([]string); ok {
		return enrichers
	}
	return names
}
