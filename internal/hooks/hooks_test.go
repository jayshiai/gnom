package hooks

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewExternalHook_DefaultTimeout(t *testing.T) {
	hook := NewExternalHook("echo", nil, 0)
	if hook.Timeout != DefaultTimeout {
		t.Errorf("Timeout = %v, want %v", hook.Timeout, DefaultTimeout)
	}
}

func TestNewExternalHook_CustomTimeout(t *testing.T) {
	hook := NewExternalHook("echo", nil, 60*time.Second)
	if hook.Timeout != 60*time.Second {
		t.Errorf("Timeout = %v, want 60s", hook.Timeout)
	}
}

func TestExternalHook_ExecuteRaw_ValidJSON(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("skipping external command tests")
	}

	script := `#!/bin/sh
echo '{"result": "ok"}'
`

	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "output.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	hook := NewExternalHook("/bin/sh", []string{scriptPath}, 5*time.Second)

	result, err := hook.ExecuteRaw(context.Background(), map[string]string{"input": "data"})
	if err != nil {
		t.Fatalf("ExecuteRaw: %v", err)
	}

	if result["result"] != "ok" {
		t.Errorf("result = %v, want 'ok'", result["result"])
	}
}

func TestExecuteScoreHook_ValidOutput(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("skipping external command tests")
	}

	script := `#!/bin/sh
cat > /dev/null
echo '{"score": 7}'
`

	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "score.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	hook := NewExternalHook("/bin/sh", []string{scriptPath}, 5*time.Second)

	node := NodeData{ID: "test-node", Name: "TestFunc"}
	graph := GraphData{}

	score, err := ExecuteScoreHook(context.Background(), hook, node, graph)
	if err != nil {
		t.Fatalf("ExecuteScoreHook: %v", err)
	}

	if score != 7 {
		t.Errorf("score = %d, want 7", score)
	}
}

func TestExecutePostParseHook_Filter(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("skipping external command tests")
	}

	script := `#!/bin/sh
input=$(cat)
echo "$input" | sed 's/"removeThis"/"keepThis"/g'
`

	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "filter.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	hook := NewExternalHook("/bin/sh", []string{scriptPath}, 10*time.Second)

	nodes := []NodeData{
		{ID: "1", Name: "keepThis"},
		{ID: "2", Name: "removeThis"},
	}

	result, err := ExecutePostParseHook(context.Background(), hook, nodes)
	if err != nil {
		t.Fatalf("ExecutePostParseHook: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("len(result) = %d, want 2", len(result))
	}
}

func TestExecutePostParseHook_InvalidJSON(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("skipping external command tests")
	}

	script := `#!/bin/sh
echo "not valid json"
`

	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "invalid.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	hook := NewExternalHook("/bin/sh", []string{scriptPath}, 5*time.Second)

	nodes := []NodeData{{ID: "1", Name: "Test"}}

	_, err := ExecutePostParseHook(context.Background(), hook, nodes)
	if err == nil {
		t.Error("expected error for invalid JSON output")
	}
}

func TestExecuteScoreHook_MissingScoreField(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("skipping external command tests")
	}

	script := `#!/bin/sh
echo '{"other": "field"}'
`

	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "noscore.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	hook := NewExternalHook("/bin/sh", []string{scriptPath}, 5*time.Second)

	node := NodeData{ID: "test", Name: "Test"}
	graph := GraphData{}

	_, err := ExecuteScoreHook(context.Background(), hook, node, graph)
	if err == nil {
		t.Error("expected error for missing score field")
	}
}

func TestScoreExecutor_ExecuteAll(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("skipping external command tests")
	}

	script := `#!/bin/sh
cat > /dev/null
echo '{"score": 5}'
`

	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "score.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	hook := NewExternalHook("/bin/sh", []string{scriptPath}, 5*time.Second)
	executor := NewScoreExecutor(2)

	nodes := []NodeData{
		{ID: "a", Name: "FuncA"},
		{ID: "b", Name: "FuncB"},
		{ID: "c", Name: "FuncC"},
	}
	graph := GraphData{}

	scores, err := executor.ExecuteAll(context.Background(), hook, nodes, graph)
	if err != nil {
		t.Fatalf("ExecuteAll: %v", err)
	}

	if len(scores) != 3 {
		t.Errorf("len(scores) = %d, want 3", len(scores))
	}

	for id, score := range scores {
		if score != 5 {
			t.Errorf("scores[%s] = %d, want 5", id, score)
		}
	}
}

func TestGoHookFunc_Execute(t *testing.T) {
	hook := GoHookFunc[map[string]any](func(ctx context.Context, input map[string]any) (map[string]any, error) {
		input["processed"] = true
		return input, nil
	})

	result, err := hook.Execute(context.Background(), map[string]any{"input": "data"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if result["processed"] != true {
		t.Error("expected processed to be true")
	}
}

func TestExternalHook_Timeout(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("skipping external command tests")
	}

	script := `#!/bin/sh
sleep 10
echo '{"score": 1}'
`

	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "slow.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	hook := NewExternalHook("/bin/sh", []string{scriptPath}, 100*time.Millisecond)

	node := NodeData{ID: "test", Name: "Test"}
	graph := GraphData{}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	_, err := ExecuteScoreHook(ctx, hook, node, graph)
	if err == nil {
		t.Error("expected timeout error")
	}
}