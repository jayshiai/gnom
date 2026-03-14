package parsing

import (
	"context"
	"embed"
	"fmt"
	"sync"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/javascript"
	"github.com/smacker/go-tree-sitter/python"
	"github.com/smacker/go-tree-sitter/rust"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

//go:embed queries/*.scm
var queryFS embed.FS

type Parser struct {
	language string
	parser   *sitter.Parser
	grammar  *sitter.Language
	query    *sitter.Query
}

type parserPool struct {
	parsers []*Parser
	mu      sync.Mutex
	cond    *sync.Cond
}

func newParserPool(parsers []*Parser) *parserPool {
	pp := &parserPool{
		parsers: parsers,
	}
	pp.cond = sync.NewCond(&pp.mu)
	return pp
}

func (pp *parserPool) acquire() *Parser {
	pp.mu.Lock()
	defer pp.mu.Unlock()

	for len(pp.parsers) == 0 {
		pp.cond.Wait()
	}

	p := pp.parsers[0]
	pp.parsers = pp.parsers[1:]
	return p
}

func (pp *parserPool) release(p *Parser) {
	pp.mu.Lock()
	defer pp.mu.Unlock()

	pp.parsers = append(pp.parsers, p)
	pp.cond.Signal()
}

type ParserRegistry struct {
	mu    sync.RWMutex
	pools map[string]*parserPool
}

func NewParserRegistry() *ParserRegistry {
	return &ParserRegistry{
		pools: make(map[string]*parserPool),
	}
}

func (r *ParserRegistry) Register(language string, grammar *sitter.Language, queryContent string, poolSize int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if poolSize <= 0 {
		poolSize = 1
	}

	parsers := make([]*Parser, 0, poolSize)
	for i := 0; i < poolSize; i++ {
		parser := sitter.NewParser()
		parser.SetLanguage(grammar)

		query, err := sitter.NewQuery([]byte(queryContent), grammar)
		if err != nil {
			for _, p := range parsers {
				p.parser.Close()
			}
			return fmt.Errorf("compile query for %s: %w", language, err)
		}

		parsers = append(parsers, &Parser{
			language: language,
			parser:   parser,
			grammar:  grammar,
			query:    query,
		})
	}

	r.pools[language] = newParserPool(parsers)
	return nil
}

func (r *ParserRegistry) Acquire(language string) (*Parser, bool) {
	r.mu.RLock()
	pool, ok := r.pools[language]
	r.mu.RUnlock()

	if !ok {
		return nil, false
	}

	return pool.acquire(), true
}

func (r *ParserRegistry) Release(p *Parser) {
	r.mu.RLock()
	pool, ok := r.pools[p.language]
	r.mu.RUnlock()

	if ok {
		pool.release(p)
	}
}

func (r *ParserRegistry) Languages() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	langs := make([]string, 0, len(r.pools))
	for l := range r.pools {
		langs = append(langs, l)
	}
	return langs
}

func (p *Parser) Parse(ctx context.Context, content []byte) (*sitter.Tree, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tree := p.parser.Parse(nil, content)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse content")
	}

	return tree, nil
}

func (p *Parser) Query() *sitter.Query {
	return p.query
}

func (p *Parser) Grammar() *sitter.Language {
	return p.grammar
}

func (p *Parser) Language() string {
	return p.language
}

func loadQuery(lang string) (string, error) {
	data, err := queryFS.ReadFile("queries/" + lang + ".scm")
	if err != nil {
		return "", fmt.Errorf("read query file for %s: %w", lang, err)
	}
	return string(data), nil
}

func DefaultRegistry(poolSize int) (*ParserRegistry, error) {
	registry := NewParserRegistry()

	goQuery, err := loadQuery("go")
	if err != nil {
		return nil, fmt.Errorf("load Go query: %w", err)
	}
	if err := registry.Register("go", golang.GetLanguage(), goQuery, poolSize); err != nil {
		return nil, fmt.Errorf("register Go: %w", err)
	}

	pythonQuery, err := loadQuery("python")
	if err != nil {
		return nil, fmt.Errorf("load Python query: %w", err)
	}
	if err := registry.Register("python", python.GetLanguage(), pythonQuery, poolSize); err != nil {
		return nil, fmt.Errorf("register Python: %w", err)
	}

	typescriptQuery, err := loadQuery("typescript")
	if err != nil {
		return nil, fmt.Errorf("load TypeScript query: %w", err)
	}
	if err := registry.Register("typescript", typescript.GetLanguage(), typescriptQuery, poolSize); err != nil {
		return nil, fmt.Errorf("register TypeScript: %w", err)
	}

	javascriptQuery, err := loadQuery("javascript")
	if err != nil {
		return nil, fmt.Errorf("load JavaScript query: %w", err)
	}
	if err := registry.Register("javascript", javascript.GetLanguage(), javascriptQuery, poolSize); err != nil {
		return nil, fmt.Errorf("register JavaScript: %w", err)
	}

	rustQuery, err := loadQuery("rust")
	if err != nil {
		return nil, fmt.Errorf("load Rust query: %w", err)
	}
	if err := registry.Register("rust", rust.GetLanguage(), rustQuery, poolSize); err != nil {
		return nil, fmt.Errorf("register Rust: %w", err)
	}

	return registry, nil
}
