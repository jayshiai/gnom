package output

import "github.com/jayshiai/gnom/internal/types"

type Manifest struct {
	Repo         string                 `json:"repo"`
	Commit       string                 `json:"commit"`
	AnalyzedAt   string                 `json:"analyzed_at"`
	GnomVersion  string                 `json:"gnom_version"`
	Languages    []string               `json:"languages"`
	Stats        StatsJSON              `json:"stats"`
	Index        map[string]IndexEntry  `json:"index"`
	FileHashes   map[string]string      `json:"file_hashes"`
}

type StatsJSON struct {
	FilesAnalyzed    int    `json:"files_analyzed"`
	FilesSkipped     int    `json:"files_skipped"`
	NodesExtracted   int    `json:"nodes_extracted"`
	EdgesResolved    int    `json:"edges_resolved"`
	EdgesUnresolved  int    `json:"edges_unresolved"`
	NodesEnriched    int    `json:"nodes_enriched"`
	DurationSeconds  float64 `json:"duration_seconds"`
}

type IndexEntry struct {
	Name      string `json:"name"`
	File      string `json:"file"`
	LineStart int    `json:"line_start"`
}

type GraphJSON struct {
	Nodes []NodeJSON `json:"nodes"`
	Edges []EdgeJSON `json:"edges"`
	Meta  MetaJSON   `json:"meta"`
}

type NodeJSON struct {
	ID             string   `json:"id"`
	Type           string   `json:"type"`
	Name           string   `json:"name"`
	File           string   `json:"file"`
	LineStart      int      `json:"line_start"`
	LineEnd        int      `json:"line_end"`
	Signature      string   `json:"signature"`
	Language       string   `json:"language"`
	Complexity     int      `json:"complexity"`
	LOC            int      `json:"loc"`
	CalledBy       []string `json:"called_by"`
	Calls          []string `json:"calls"`
	FanIn          int      `json:"fan_in"`
	FanOut         int      `json:"fan_out"`
	HeuristicScore int      `json:"heuristic_score"`
}

type EdgeJSON struct {
	From       string   `json:"from"`
	To         string   `json:"to"`
	ToName     string   `json:"to_name"`
	Type       string   `json:"type"`
	Resolution string   `json:"resolution"`
	Ambiguous  []string `json:"ambiguous,omitempty"`
}

type MetaJSON struct {
	RepoPath        string          `json:"repo_path"`
	CommitHash      string          `json:"commit_hash"`
	Languages       map[string]int  `json:"languages"`
	TotalNodes      int             `json:"total_nodes"`
	TotalEdges      int             `json:"total_edges"`
	ResolvedEdges   int             `json:"resolved_edges"`
	UnresolvedEdges int             `json:"unresolved_edges"`
}

type EnrichmentFile struct {
	NodeID       string         `json:"node_id"`
	EnrichersRun []string       `json:"enrichers_run"`
	Data         map[string]any `json:"data"`
}

type EnrichmentErrorsJSON struct {
	Count  int                      `json:"count"`
	Errors []types.EnrichmentError  `json:"errors"`
}
