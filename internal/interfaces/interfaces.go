package interfaces

import (
	"context"
	"log"

	"github.com/jayshiai/gnom/internal/types"
)

type LLMClient interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

type Enricher interface {
	Name() string
	Enrich(ctx context.Context, node types.Node, gctx types.GraphContext) (map[string]any, error)
}

type LanguageParser interface {
	Language() string
	Parse(ctx context.Context, file types.FileRecord) ([]types.RawNode, error)
}

type ProgressLogger interface {
	Stage(name string)
	Progress(current, total int)
	ProgressWithInfo(current, total int, info string)
	Warn(msg string)
	Fail(msg string)
	Done()
	DoneWithSummary(summary string)
}

type contextKey struct{}

var progressLoggerKey contextKey

func WithProgressLogger(ctx context.Context, l ProgressLogger) context.Context {
	return context.WithValue(ctx, progressLoggerKey, l)
}

func ProgressLoggerFromContext(ctx context.Context) ProgressLogger {
	v := ctx.Value(progressLoggerKey)
	if v == nil {
		return noopProgressLogger{}
	}
	l, ok := v.(ProgressLogger)
	if !ok {
		log.Printf("WARN: ProgressLoggerFromContext: unexpected type %T", v)
		return noopProgressLogger{}
	}
	return l
}

type noopProgressLogger struct{}

func (noopProgressLogger) Stage(name string)                               {}
func (noopProgressLogger) Progress(current, total int)                     {}
func (noopProgressLogger) ProgressWithInfo(current, total int, info string) {}
func (noopProgressLogger) Warn(msg string)                                 {}
func (noopProgressLogger) Fail(msg string)                                 {}
func (noopProgressLogger) Done()                                           {}
func (noopProgressLogger) DoneWithSummary(summary string)                  {}
