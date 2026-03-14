package hooks

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

const DefaultTimeout = 30 * time.Second

type Hook[T any] interface {
	Execute(ctx context.Context, input T) (T, error)
}

type GoHookFunc[T any] func(ctx context.Context, input T) (T, error)

func (f GoHookFunc[T]) Execute(ctx context.Context, input T) (T, error) {
	return f(ctx, input)
}

type ExternalHook struct {
	Command string
	Args    []string
	Timeout time.Duration
}

func NewExternalHook(command string, args []string, timeout time.Duration) *ExternalHook {
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &ExternalHook{
		Command: command,
		Args:    args,
		Timeout: timeout,
	}
}

func (h *ExternalHook) ExecuteRaw(ctx context.Context, input any) (map[string]any, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, h.Timeout)
	defer cancel()

	inputJSON, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("marshal input: %w", err)
	}

	cmd := exec.CommandContext(timeoutCtx, h.Command, h.Args...)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("create stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("create stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start command: %w", err)
	}

	if _, err := stdin.Write(inputJSON); err != nil {
		return nil, fmt.Errorf("write stdin: %w", err)
	}
	stdin.Close()

	var result map[string]any
	if err := json.NewDecoder(stdout).Decode(&result); err != nil {
		cmd.Wait()
		return nil, fmt.Errorf("decode stdout: %w", err)
	}

	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("command failed: %w", err)
	}

	return result, nil
}

type PostParseInput struct {
	Nodes []NodeData `json:"nodes"`
}

type PostParseOutput struct {
	Nodes []NodeData `json:"nodes"`
}

type PostBuildInput struct {
	Graph GraphData `json:"graph"`
}

type PostBuildOutput struct {
	Graph GraphData `json:"graph"`
}

type ScoreInput struct {
	Node  NodeData  `json:"node"`
	Graph GraphData `json:"graph"`
}

type ScoreOutput struct {
	Score int `json:"score"`
}

type NodeData struct {
	ID          string     `json:"id"`
	Type        string     `json:"type"`
	Name        string     `json:"name"`
	File        string     `json:"file"`
	LineStart   int        `json:"line_start"`
	LineEnd     int        `json:"line_end"`
	Signature   string     `json:"signature"`
	Source      string     `json:"source"`
	Language    string     `json:"language"`
	CallSites   []CallSite `json:"call_sites"`
	Complexity  int        `json:"complexity"`
	LOC         int        `json:"loc"`
	CalledBy    []string   `json:"called_by"`
	Calls       []string   `json:"calls"`
	FanIn       int        `json:"fan_in"`
	FanOut      int        `json:"fan_out"`
}

type CallSite struct {
	CalleeName     string `json:"callee_name"`
	CalleeReceiver string `json:"callee_receiver"`
	Line           int    `json:"line"`
}

type GraphData struct {
	Nodes map[string]NodeData `json:"nodes"`
	Edges []EdgeData          `json:"edges"`
	Meta  MetaData            `json:"meta"`
}

type EdgeData struct {
	From       string   `json:"from"`
	To         string   `json:"to"`
	ToName     string   `json:"to_name"`
	Type       string   `json:"type"`
	Resolution string   `json:"resolution"`
	Ambiguous  []string `json:"ambiguous"`
}

type MetaData struct {
	RepoPath        string         `json:"repo_path"`
	CommitHash      string         `json:"commit_hash"`
	Languages       map[string]int `json:"languages"`
	TotalNodes      int            `json:"total_nodes"`
	TotalEdges      int            `json:"total_edges"`
	ResolvedEdges   int            `json:"resolved_edges"`
	UnresolvedEdges int            `json:"unresolved_edges"`
}

func ExecutePostParseHook(ctx context.Context, hook *ExternalHook, nodes []NodeData) ([]NodeData, error) {
	input := PostParseInput{Nodes: nodes}
	result, err := hook.ExecuteRaw(ctx, input)
	if err != nil {
		return nil, err
	}

	outputBytes, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("remarshal result: %w", err)
	}

	var output PostParseOutput
	if err := json.Unmarshal(outputBytes, &output); err != nil {
		return nil, fmt.Errorf("unmarshal output: %w", err)
	}

	return output.Nodes, nil
}

func ExecuteScoreHook(ctx context.Context, hook *ExternalHook, node NodeData, graph GraphData) (int, error) {
	input := ScoreInput{Node: node, Graph: graph}
	result, err := hook.ExecuteRaw(ctx, input)
	if err != nil {
		return 0, err
	}

	score, ok := result["score"].(float64)
	if !ok {
		return 0, fmt.Errorf("score not found or invalid type in result")
	}

	return int(score), nil
}
