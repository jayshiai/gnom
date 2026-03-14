package enrichment

import (
	"strings"

	"github.com/jayshiai/gnom/internal/types"
)

type ContextBuilder struct {
	defaultBudget int
}

func NewContextBuilder(defaultBudget int) *ContextBuilder {
	if defaultBudget <= 0 {
		defaultBudget = 4000
	}
	return &ContextBuilder{defaultBudget: defaultBudget}
}

func (b *ContextBuilder) Build(node types.Node, graph *types.Graph, budget int) types.GraphContext {
	if budget <= 0 {
		budget = b.defaultBudget
	}

	ctx := types.GraphContext{
		Node:        node,
		Callees:     []types.Node{},
		Callers:     []types.Node{},
		Types:       []types.Node{},
		TokenBudget: budget,
		TokensUsed:  0,
	}

	nodeTokens := estimateTokens(node.Source)
	ctx.TokensUsed += nodeTokens

	remainingBudget := budget - nodeTokens

	calleeNodes := b.resolveNodes(node.Calls, graph.Nodes)
	callerNodes := b.resolveNodes(node.CalledBy, graph.Nodes)

	for _, callee := range calleeNodes {
		if remainingBudget <= 0 {
			break
		}

		calleeTokens := estimateTokens(callee.Source)
		if calleeTokens <= remainingBudget {
			ctx.Callees = append(ctx.Callees, callee)
			ctx.TokensUsed += calleeTokens
			remainingBudget -= calleeTokens
		} else {
			sigTokens := estimateTokens(callee.Signature)
			truncatedCallee := types.Node{
				RawNode: types.RawNode{
					ID:        callee.ID,
					Type:      callee.Type,
					Name:      callee.Name,
					File:      callee.File,
					LineStart: callee.LineStart,
					LineEnd:   callee.LineEnd,
					Signature: callee.Signature,
					Source:    callee.Signature,
					Language:  callee.Language,
				},
			}
			ctx.Callees = append(ctx.Callees, truncatedCallee)
			ctx.TokensUsed += sigTokens
			remainingBudget -= sigTokens
		}
	}

	for _, caller := range callerNodes {
		sigTokens := estimateTokens(caller.Signature)
		if sigTokens <= remainingBudget {
			signatureOnlyCaller := types.Node{
				RawNode: types.RawNode{
					ID:        caller.ID,
					Type:      caller.Type,
					Name:      caller.Name,
					File:      caller.File,
					LineStart: caller.LineStart,
					LineEnd:   caller.LineEnd,
					Signature: caller.Signature,
					Source:    caller.Signature,
					Language:  caller.Language,
				},
			}
			ctx.Callers = append(ctx.Callers, signatureOnlyCaller)
			ctx.TokensUsed += sigTokens
			remainingBudget -= sigTokens
		}
	}

	return ctx
}

func (b *ContextBuilder) resolveNodes(ids []string, nodes map[string]types.Node) []types.Node {
	result := make([]types.Node, 0, len(ids))
	for _, id := range ids {
		if node, ok := nodes[id]; ok {
			result = append(result, node)
		}
	}
	return result
}

func estimateTokens(text string) int {
	return len(text) / 4
}

func truncateToBudget(text string, budget int) string {
	maxChars := budget * 4
	if len(text) <= maxChars {
		return text
	}
	truncated := text[:maxChars]
	if lastNewline := strings.LastIndex(truncated, "\n"); lastNewline > 0 {
		truncated = truncated[:lastNewline]
	}
	return truncated + "\n... [truncated]"
}
