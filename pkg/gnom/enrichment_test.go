package gnom

import (
	"context"
	"testing"
)

type mockLLMClient struct {
	response string
	err      error
}

func (m *mockLLMClient) Complete(ctx context.Context, prompt string) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	return m.response, nil
}

func TestNewPromptTemplate_EmptyUsesDefault(t *testing.T) {
	pt, err := NewPromptTemplate("")
	if err != nil {
		t.Fatalf("NewPromptTemplate: %v", err)
	}
	if pt.template == nil {
		t.Error("template is nil")
	}
}

func TestNewPromptTemplate_CustomTemplate(t *testing.T) {
	custom := "Custom: {{.Node.Name}}"
	pt, err := NewPromptTemplate(custom)
	if err != nil {
		t.Fatalf("NewPromptTemplate: %v", err)
	}

	node := Node{RawNode: RawNode{Name: "TestFunc"}}
	gctx := GraphContext{}

	result, err := pt.Execute(node, gctx)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if result != "Custom: TestFunc" {
		t.Errorf("result = %q, want %q", result, "Custom: TestFunc")
	}
}

func TestPromptTemplate_Execute_AllFields(t *testing.T) {
	pt, err := NewPromptTemplate("{{.Node.Name}}|{{.Node.Type}}|{{.Node.File}}|{{.Node.LineStart}}")
	if err != nil {
		t.Fatalf("NewPromptTemplate: %v", err)
	}

	node := Node{
		RawNode: RawNode{
			Name:      "MyFunc",
			Type:      "function",
			File:      "main.go",
			LineStart: 10,
		},
	}
	gctx := GraphContext{}

	result, err := pt.Execute(node, gctx)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	expected := "MyFunc|function|main.go|10"
	if result != expected {
		t.Errorf("result = %q, want %q", result, expected)
	}
}

func TestPromptTemplate_Execute_ContextFields(t *testing.T) {
	pt, err := NewPromptTemplate("{{range .Context.Callers}}{{.Name}}{{end}}|{{range .Context.Callees}}{{.Name}}{{end}}")
	if err != nil {
		t.Fatalf("NewPromptTemplate: %v", err)
	}

	node := Node{}
	gctx := GraphContext{
		Callers: []Node{{RawNode: RawNode{Name: "CallerA"}}},
		Callees: []Node{{RawNode: RawNode{Name: "CalleeB"}}},
	}

	result, err := pt.Execute(node, gctx)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	expected := "CallerA|CalleeB"
	if result != expected {
		t.Errorf("result = %q, want %q", result, expected)
	}
}

func TestParseJSONResponse_PlainJSON(t *testing.T) {
	input := `{"why_exists": "test reason", "inputs": []}`

	result, err := parseJSONResponse(input)
	if err != nil {
		t.Fatalf("parseJSONResponse: %v", err)
	}

	if result["why_exists"] != "test reason" {
		t.Errorf("why_exists = %v, want 'test reason'", result["why_exists"])
	}
}

func TestParseJSONResponse_MarkdownCodeBlock(t *testing.T) {
	input := "```json\n{\"why_exists\": \"test\"}\n```"

	result, err := parseJSONResponse(input)
	if err != nil {
		t.Fatalf("parseJSONResponse: %v", err)
	}

	if result["why_exists"] != "test" {
		t.Errorf("why_exists = %v, want 'test'", result["why_exists"])
	}
}

func TestParseJSONResponse_InvalidJSON(t *testing.T) {
	input := "not json at all"

	_, err := parseJSONResponse(input)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestValidateOutput_MissingField(t *testing.T) {
	data := map[string]any{
		"why_exists": "test",
	}
	required := []string{"why_exists", "inputs"}

	err := validateOutput(data, required)
	if err == nil {
		t.Error("expected error for missing field")
	}
}

func TestValidateOutput_AllFieldsPresent(t *testing.T) {
	data := map[string]any{
		"why_exists": "test",
		"inputs":     []any{},
	}
	required := []string{"why_exists", "inputs"}

	err := validateOutput(data, required)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateOutput_EmptyRequired(t *testing.T) {
	data := map[string]any{}
	required := []string{}

	err := validateOutput(data, required)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestPromptEnricher_Enrich(t *testing.T) {
	mockClient := &mockLLMClient{
		response: `{"why_exists": "test reason", "inputs": []}`,
	}

	enricher, err := NewPromptEnricher(mockClient, "Test: {{.Node.Name}}", nil)
	if err != nil {
		t.Fatalf("NewPromptEnricher: %v", err)
	}

	node := Node{RawNode: RawNode{Name: "TestFunc"}}
	gctx := GraphContext{}

	result, err := enricher.Enrich(context.Background(), node, gctx)
	if err != nil {
		t.Fatalf("Enrich: %v", err)
	}

	if result["why_exists"] != "test reason" {
		t.Errorf("why_exists = %v, want 'test reason'", result["why_exists"])
	}
}

func TestPromptEnricher_Enrich_WithValidation(t *testing.T) {
	mockClient := &mockLLMClient{
		response: `{"why_exists": "test", "inputs": []}`,
	}

	validation := &OutputValidation{
		RequiredFields: []string{"why_exists", "inputs"},
	}

	enricher, err := NewPromptEnricher(mockClient, "", validation)
	if err != nil {
		t.Fatalf("NewPromptEnricher: %v", err)
	}

	node := Node{}
	gctx := GraphContext{}

	result, err := enricher.Enrich(context.Background(), node, gctx)
	if err != nil {
		t.Fatalf("Enrich: %v", err)
	}

	if result["why_exists"] != "test" {
		t.Errorf("why_exists = %v, want 'test'", result["why_exists"])
	}
}

func TestPromptEnricher_Enrich_ValidationFails(t *testing.T) {
	mockClient := &mockLLMClient{
		response: `{"why_exists": "test"}`,
	}

	validation := &OutputValidation{
		RequiredFields: []string{"why_exists", "missing_field"},
	}

	enricher, err := NewPromptEnricher(mockClient, "", validation)
	if err != nil {
		t.Fatalf("NewPromptEnricher: %v", err)
	}

	node := Node{}
	gctx := GraphContext{}

	_, err = enricher.Enrich(context.Background(), node, gctx)
	if err == nil {
		t.Error("expected error for validation failure")
	}
}

func TestPromptEnricher_Name(t *testing.T) {
	enricher, err := NewPromptEnricher(&mockLLMClient{}, "", nil)
	if err != nil {
		t.Fatalf("NewPromptEnricher: %v", err)
	}

	if enricher.Name() != "prompt" {
		t.Errorf("Name() = %q, want 'prompt'", enricher.Name())
	}
}
