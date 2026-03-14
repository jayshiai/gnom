package hooks

import (
	"context"
	"sync"
)

type Executor struct {
	concurrency int
}

func NewExecutor(concurrency int) *Executor {
	if concurrency < 1 {
		concurrency = 1
	}
	return &Executor{concurrency: concurrency}
}

type Indexable interface {
	GetID() string
}

type ScoreExecutor struct {
	concurrency int
}

func NewScoreExecutor(concurrency int) *ScoreExecutor {
	if concurrency < 1 {
		concurrency = 1
	}
	return &ScoreExecutor{concurrency: concurrency}
}

func (e *ScoreExecutor) ExecuteAll(ctx context.Context, hook *ExternalHook, nodes []NodeData, graph GraphData) (map[string]int, error) {
	if hook == nil || len(nodes) == 0 {
		return nil, nil
	}

	scores := make(map[string]int)
	var mu sync.Mutex
	var wg sync.WaitGroup

	sem := make(chan struct{}, e.concurrency)

	for _, node := range nodes {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		wg.Add(1)
		go func(n NodeData) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			if ctx.Err() != nil {
				return
			}

			score, err := ExecuteScoreHook(ctx, hook, n, graph)
			if err != nil {
				return
			}

			mu.Lock()
			scores[n.ID] = score
			mu.Unlock()
		}(node)
	}

	wg.Wait()

	return scores, nil
}