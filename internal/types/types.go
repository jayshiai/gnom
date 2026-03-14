package types

type FileRecord struct {
	Path         string
	RelativePath string
	Hash         string
	Language     string
	Bytes        []byte
}

type RawNode struct {
	ID          string
	Type        string
	Name        string
	File        string
	LineStart   int
	LineEnd     int
	Signature   string
	Source      string
	Language    string
	CallSites   []CallSite
	Complexity  int
	LOC         int
}

type CallSite struct {
	CalleeName     string
	CalleeReceiver string
	Line           int
}

type Node struct {
	RawNode
	CalledBy       []string
	Calls          []string
	FanIn          int
	FanOut         int
	HeuristicScore int
}

type Edge struct {
	From       string
	To         string
	ToName     string
	Type       string
	Resolution string
	Ambiguous  []string
}

type GraphMeta struct {
	RepoPath         string
	CommitHash       string
	Languages        map[string]int
	TotalNodes       int
	TotalEdges       int
	ResolvedEdges    int
	UnresolvedEdges  int
}

type Graph struct {
	Nodes map[string]Node
	Edges []Edge
	Meta  GraphMeta
}

type GraphContext struct {
	Node        Node
	Callees     []Node
	Callers     []Node
	Types       []Node
	TokenBudget int
	TokensUsed  int
}

type ContractParam struct {
	Name        string `json:"name"`
	Meaning     string `json:"meaning"`
	Constraints string `json:"constraints"`
	IfWrong     string `json:"if_wrong"`
}

type ParseError struct {
	File    string
	Message string
}

type EnrichmentError struct {
	NodeID    string
	Enricher  string
	Message   string
}

type Stats struct {
	FilesAnalyzed     int
	FilesSkipped      int
	NodesExtracted    int
	EdgesResolved     int
	EdgesUnresolved   int
	NodesEnriched     int
	ParseErrors       []ParseError
	EnrichmentErrors  []EnrichmentError
	DurationSeconds   float64
}
