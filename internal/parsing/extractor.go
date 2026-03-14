package parsing

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"

	"github.com/jayshiai/gnom/internal/interfaces"
	"github.com/jayshiai/gnom/internal/types"
	sitter "github.com/smacker/go-tree-sitter"
)

type Extractor struct {
	registry *ParserRegistry
}

func NewExtractor(registry *ParserRegistry) *Extractor {
	return &Extractor{registry: registry}
}

type ParseResult struct {
	Nodes []types.RawNode
	Error *types.ParseError
}

func (e *Extractor) ExtractAll(ctx context.Context, files []types.FileRecord, maxWorkers int) ([]types.RawNode, []types.ParseError) {
	if maxWorkers <= 0 {
		maxWorkers = 1
	}

	total := len(files)
	logger := interfaces.ProgressLoggerFromContext(ctx)

	filesChan := make(chan types.FileRecord, total)
	resultsChan := make(chan ParseResult, total)

	for _, f := range files {
		filesChan <- f
	}
	close(filesChan)

	var wg sync.WaitGroup
	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for file := range filesChan {
				nodes, err := e.Extract(ctx, file)
				result := ParseResult{}
				if err != nil {
					result.Error = &types.ParseError{
						File:    file.RelativePath,
						Message: err.Error(),
					}
				} else {
					result.Nodes = nodes
				}
				resultsChan <- result
			}
		}()
	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	var allNodes []types.RawNode
	var errors []types.ParseError
	count := 0

	for result := range resultsChan {
		count++
		logger.Progress(count, total)
		if result.Error != nil {
			errors = append(errors, *result.Error)
		}
		allNodes = append(allNodes, result.Nodes...)
	}

	return allNodes, errors
}

func (e *Extractor) Extract(ctx context.Context, file types.FileRecord) ([]types.RawNode, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	parser, ok := e.registry.Acquire(file.Language)
	if !ok {
		return nil, fmt.Errorf("no parser for language: %s", file.Language)
	}
	defer e.registry.Release(parser)

	tree, err := parser.Parse(ctx, file.Bytes)
	if err != nil {
		return nil, err
	}
	defer tree.Close()

	root := tree.RootNode()
	return e.extractNodes(root, file, parser), nil
}

func (e *Extractor) extractNodes(root *sitter.Node, file types.FileRecord, parser *Parser) []types.RawNode {
	var nodes []types.RawNode

	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(parser.Query(), root)

	matchIdx := 0
	for {
		match, ok := cursor.NextMatch()
		if !ok || match == nil {
			break
		}
		matchIdx++
		if matchIdx > 100000 {
			break
		}

		nodeType := e.getMatchType(match, parser)
		if nodeType == "" {
			continue
		}

		node := e.buildNode(match, file, nodeType, parser, file.Bytes)
		if node != nil {
			nodes = append(nodes, *node)
		}
	}

	return nodes
}

func (e *Extractor) getMatchType(match *sitter.QueryMatch, parser *Parser) string {
	for _, cap := range match.Captures {
		name := parser.Query().CaptureNameForId(cap.Index)
		switch name {
		case "function", "method", "class", "struct", "interface":
			return name
		}
	}
	return ""
}

func (e *Extractor) buildNode(match *sitter.QueryMatch, file types.FileRecord, nodeType string, parser *Parser, content []byte) *types.RawNode {
	var name, signature, body, receiver string
	var startPt, endPt sitter.Point
	var bodyNode *sitter.Node

	for _, cap := range match.Captures {
		capName := parser.Query().CaptureNameForId(cap.Index)
		node := cap.Node

		switch capName {
		case "name":
			name = node.Content(content)
		case "signature":
			signature = node.Content(content)
		case "body":
			body = node.Content(content)
			bodyNode = node
		case "receiver":
			receiver = node.Content(content)
		case "function", "method", "class", "struct", "interface":
			startPt = node.StartPoint()
			endPt = node.EndPoint()
		}
	}

	if name == "" || bodyNode == nil {
		return nil
	}

	lineStart := int(startPt.Row) + 1
	lineEnd := int(endPt.Row) + 1

	callSites := e.extractCallSites(bodyNode, content)
	complexity := e.computeComplexity(bodyNode, content)
	loc := e.computeLOC(body, content)

	id := computeNodeID(name, file.RelativePath, lineStart)

	if receiver != "" && nodeType == "function" {
		nodeType = "method"
	}

	return &types.RawNode{
		ID:         id,
		Type:       nodeType,
		Name:       name,
		File:       file.RelativePath,
		LineStart:  lineStart,
		LineEnd:    lineEnd,
		Signature:  signature,
		Source:     body,
		Language:   file.Language,
		CallSites:  callSites,
		Complexity: complexity,
		LOC:        loc,
	}
}

func (e *Extractor) extractCallSites(bodyNode *sitter.Node, content []byte) []types.CallSite {
	var sites []types.CallSite

	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}

		switch n.Type() {
		case "call_expression":
			funcNode := n.ChildByFieldName("function")
			if funcNode != nil {
				calleeName := ""
				calleeReceiver := ""

				if funcNode.Type() == "identifier" {
					calleeName = funcNode.Content(content)
				} else if funcNode.Type() == "selector_expression" || funcNode.Type() == "member_expression" || funcNode.Type() == "attribute" || funcNode.Type() == "field_expression" {
					field := funcNode.ChildByFieldName("field")
					operand := funcNode.ChildByFieldName("operand")
					if field != nil {
						calleeName = field.Content(content)
					}
					if operand != nil {
						calleeReceiver = operand.Content(content)
					}
				}

				if calleeName != "" {
					sites = append(sites, types.CallSite{
						CalleeName:     calleeName,
						CalleeReceiver: calleeReceiver,
						Line:           int(n.StartPoint().Row) + 1,
					})
				}
			}
		}

		for i := 0; i < int(n.ChildCount()); i++ {
			walk(n.Child(i))
		}
	}

	walk(bodyNode)
	return sites
}

func (e *Extractor) computeComplexity(bodyNode *sitter.Node, content []byte) int {
	complexity := 1

	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}

		switch n.Type() {
		case "if_statement", "for_statement", "for_in_statement", "for_expression", "while_statement", "case_clause", "match_expression", "if_expression":
			complexity++
		case "binary_expression":
			if n.ChildCount() >= 2 {
				op := n.Child(1)
				if op != nil && (op.Content(content) == "&&" || op.Content(content) == "||") {
					complexity++
				}
			}
		case "conditional_expression":
			complexity++
		}

		for i := 0; i < int(n.ChildCount()); i++ {
			walk(n.Child(i))
		}
	}

	walk(bodyNode)
	return complexity
}

func (e *Extractor) computeLOC(body string, content []byte) int {
	lines := strings.Split(body, "\n")
	loc := 0
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
			continue
		}
		loc++
	}
	return loc
}

func computeNodeID(name, relativePath string, lineStart int) string {
	data := fmt.Sprintf("%s:%s:%d", relativePath, name, lineStart)
	h := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%s:%s", name, hex.EncodeToString(h[:16]))
}
