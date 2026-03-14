package gnom

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"

	"github.com/jayshiai/gnom/internal/interfaces"
)

const DefaultPromptTemplate = `Analyze this code entity for a developer who needs to understand its purpose and usage.

## Entity Information
- **Name**: {{.Node.Name}}
- **Type**: {{.Node.Type}}
- **Location**: {{.Node.File}}:{{.Node.LineStart}}-{{.Node.LineEnd}}
- **Language**: {{.Node.Language}}
- **Complexity**: {{.Node.Complexity}} (cyclomatic)
- **Lines of Code**: {{.Node.LOC}}

## Signature
` + "```" + `
{{.Node.Signature}}
` + "```" + `

## Source Code
` + "```" + `{{.Node.Language}}
{{.Node.Source}}
` + "```" + `

{{if .Context.Callers}}
## Called By
{{range .Context.Callers}}
- **{{.Name}}** ({{.File}}:{{.LineStart}})
{{end}}
{{end}}

{{if .Context.Callees}}
## Calls
{{range .Context.Callees}}
- **{{.Name}}** ({{.File}}:{{.LineStart}})
{{end}}
{{end}}

## Task
Analyze this code and return a JSON object with semantic metadata that cannot be derived from reading the source alone. Focus on WHY this exists, WHAT it's for, and HOW it should be used correctly.

Return ONLY valid JSON (no markdown, no explanation):
{
  "inputs": [
    {
      "name": "parameter name",
      "meaning": "what this parameter represents semantically, not its type",
      "constraints": "valid values, ranges, or preconditions",
      "if_wrong": "what happens if constraint is violated"
    }
  ],
  "outputs": [
    {
      "name": "return value name",
      "meaning": "what this represents semantically",
      "constraints": "guarantees about the return value",
      "if_wrong": "what indicates a problem"
    }
  ],
  "why_exists": "why this function was written - what problem it solves",
  "why_needed": "why it's a separate function rather than inlined",
  "who_calls_it": "what kind of code or modules call this",
  "when_its_called": "under what circumstances or conditions",
  "misuse_risks": ["ways this function is commonly misunderstood or misused"],
  "concepts": ["non-obvious programming/domain concepts required to understand this code"]
}

DO NOT describe what the code does line by line. Focus on intent, contract, and context.`

type PromptTemplate struct {
	template *template.Template
}

func NewPromptTemplate(tmpl string) (*PromptTemplate, error) {
	if tmpl == "" {
		tmpl = DefaultPromptTemplate
	}
	t, err := template.New("enrichment").Parse(tmpl)
	if err != nil {
		return nil, fmt.Errorf("parse template: %w", err)
	}
	return &PromptTemplate{template: t}, nil
}

func (pt *PromptTemplate) Execute(node Node, ctx GraphContext) (string, error) {
	data := struct {
		Node    Node
		Context GraphContext
	}{
		Node:    node,
		Context: ctx,
	}

	var buf bytes.Buffer
	if err := pt.template.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}
	return buf.String(), nil
}

type OutputValidation struct {
	RequiredFields []string `json:"required_fields"`
}

type PromptEnricher struct {
	name      string
	client    LLMClient
	template  *PromptTemplate
	validator *OutputValidation
}

func NewPromptEnricher(client LLMClient, tmpl string, validation *OutputValidation) (*PromptEnricher, error) {
	pt, err := NewPromptTemplate(tmpl)
	if err != nil {
		return nil, err
	}
	return &PromptEnricher{
		name:      "prompt",
		client:    client,
		template:  pt,
		validator: validation,
	}, nil
}

func (e *PromptEnricher) Name() string {
	return e.name
}

func (e *PromptEnricher) Enrich(ctx context.Context, node Node, gctx GraphContext) (map[string]any, error) {
	prompt, err := e.template.Execute(node, gctx)
	if err != nil {
		return nil, fmt.Errorf("build prompt: %w", err)
	}

	response, err := e.client.Complete(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("llm complete: %w", err)
	}

	result, err := parseJSONResponse(response)
	if err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	if e.validator != nil {
		if err := validateOutput(result, e.validator.RequiredFields); err != nil {
			return nil, fmt.Errorf("validate output: %w", err)
		}
	}

	return result, nil
}

func parseJSONResponse(response string) (map[string]any, error) {
	response = strings.TrimSpace(response)

	if strings.HasPrefix(response, "```") {
		lines := strings.Split(response, "\n")
		if len(lines) > 2 {
			response = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}

	response = strings.TrimSpace(response)

	var result map[string]any
	if err := json.Unmarshal([]byte(response), &result); err != nil {
		return nil, fmt.Errorf("unmarshal json: %w (response: %.200s)", err, response)
	}

	return result, nil
}

func validateOutput(data map[string]any, required []string) error {
	for _, field := range required {
		if _, ok := data[field]; !ok {
			return fmt.Errorf("missing required field: %s", field)
		}
	}
	return nil
}

var _ interfaces.Enricher = (*PromptEnricher)(nil)
