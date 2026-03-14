package gnom

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/jayshiai/gnom/internal/interfaces"
	"golang.org/x/term"
)

type Logger = interfaces.ProgressLogger

type stdLogger struct {
	mu        sync.Mutex
	w         io.Writer
	stageName string
	start     time.Time
	isTTY     bool
}

func NewLogger(w io.Writer) Logger {
	f, ok := w.(interface{ Fd() uintptr })
	isTTY := ok && term.IsTerminal(int(f.Fd()))
	return &stdLogger{
		w:     w,
		isTTY: isTTY,
	}
}

func NewDefaultLogger() Logger {
	return NewLogger(os.Stderr)
}

func WithLogger(ctx context.Context, l Logger) context.Context {
	return interfaces.WithProgressLogger(ctx, l)
}

func (l *stdLogger) Stage(name string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.stageName = name
	l.start = time.Now()

	if !l.isTTY {
		return
	}

	fmt.Fprintf(l.w, "\r\x1b[K\x1b[2m● %s...\x1b[0m", name)
	if f, ok := l.w.(interface{ Flush() error }); ok {
		f.Flush()
	}
}

func (l *stdLogger) Progress(current, total int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !l.isTTY || total == 0 {
		return
	}

	fmt.Fprintf(l.w, "\r\x1b[K\x1b[2m● %s\x1b[0m %d/%d", l.stageName, current, total)
}

func (l *stdLogger) ProgressWithInfo(current, total int, info string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !l.isTTY || total == 0 {
		return
	}

	fmt.Fprintf(l.w, "\r\x1b[K\x1b[2m● %s\x1b[0m %d/%d %s", l.stageName, current, total, info)
}

func (l *stdLogger) Warn(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !l.isTTY {
		return
	}

	fmt.Fprintf(l.w, "\r\x1b[K\x1b[33m⚠ %s\x1b[0m\n", msg)
}

func (l *stdLogger) Fail(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !l.isTTY {
		return
	}

	fmt.Fprintf(l.w, "\r\x1b[K\x1b[31m✗ %s\x1b[0m\n", msg)
}

func (l *stdLogger) Done() {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !l.isTTY {
		return
	}

	elapsed := time.Since(l.start)
	durStr := formatDuration(elapsed)
	fmt.Fprintf(l.w, "\r\x1b[K\x1b[32m✓ %s\x1b[0m \x1b[2m(%s)\x1b[0m\n", l.stageName, durStr)
}

func (l *stdLogger) DoneWithSummary(summary string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !l.isTTY {
		return
	}

	elapsed := time.Since(l.start)
	durStr := formatDuration(elapsed)
	fmt.Fprintf(l.w, "\r\x1b[K\x1b[32m✓ %s\x1b[0m \x1b[2m(%s)\x1b[0m %s\n", l.stageName, durStr, summary)
}

func formatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.1fs", d.Seconds())
}
