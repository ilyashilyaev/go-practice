package pool

import (
	"context"
	"fmt"
	"sync"
)

func Process(ctx context.Context, items []string, limit int, fn func(context.Context, string) error) error {
	if limit <= 0 {
		return fmt.Errorf("limit must be positive, got %d", limit)
	}
	childCtx, childCancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	var firstErr error
	var mu sync.Mutex
	sem := make(chan struct{}, limit)
	defer childCancel()
loop:
	for _, item := range items {
		select {
		case sem <- struct{}{}:
			wg.Add(1)
			go func() {
				defer func() { <-sem }()
				defer wg.Done()
				err := fn(childCtx, item)
				if err != nil {
					mu.Lock()
					defer mu.Unlock()
					if firstErr == nil {
						firstErr = err
						childCancel()
					}
				}
			}()
		case <-childCtx.Done():
			break loop
		}
	}
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}
