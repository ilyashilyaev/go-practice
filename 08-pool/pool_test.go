package pool

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestProcess_RespectsLimit(t *testing.T) {
	const limit = 3

	items := make([]string, 20) // 20 строк

	var active atomic.Int64  // сколько работает прямо сейчас
	var maxSeen atomic.Int64 // максимум за всё время
	var calls atomic.Int64   // сколько раз вызвана fn

	var mu sync.Mutex // для обновления maxSeen

	fn := func(ctx context.Context, item string) error {
		calls.Add(1)
		cur := active.Add(1)
		mu.Lock()
		if cur > maxSeen.Load() {
			maxSeen.Store(cur)
		}
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		active.Add(-1)
		return nil
	}

	err := Process(context.Background(), items, limit, fn)

	if err != nil {
		t.Errorf("Process return error: %v", err)
	}
	if maxSeen.Load() > limit {
		t.Errorf("it worked simultaneously %d gorutine, limit %d", maxSeen.Load(), limit)
	}
	if calls.Load() != int64(len(items)) {
		t.Errorf("fn called %d times, expected %d", calls.Load(), len(items))
	}
}

func TestProcess_ReturnsFirstError(t *testing.T) {
	const limit = 3
	const failOn = "item-5"

	errBoom := errors.New("boom")

	items := make([]string, 20)
	for i := range items {
		items[i] = fmt.Sprintf("item-%d", i)
	}

	var cancelled atomic.Int64 // сколько задач получили отмену

	fn := func(ctx context.Context, item string) error {
		if item == failOn {
			return errBoom
		}
		select {
		case <-ctx.Done():
			cancelled.Add(1)
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
			return nil
		}
	}

	err := Process(context.Background(), items, limit, fn)
	if !errors.Is(err, errBoom) {
		t.Errorf("Process return %v, wait %v", err, errBoom)
	}
	if cancelled.Load() == 0 {
		t.Errorf("no task was canceled after the first error.")
	}
}

func TestProcess_CancelFromOutside(t *testing.T) {
	const limit = 3

	items := make([]string, 50)
	for i := range items {
		items[i] = fmt.Sprintf("item-%d", i)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var started atomic.Int64

	fn := func(ctx context.Context, item string) error {
		n := started.Add(1)
		if n == 10 {
			cancel() // отменяем снаружи, дойдя до десятой задачи
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(20 * time.Millisecond):
			return nil
		}
	}

	err := Process(ctx, items, limit, fn)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Process return %v, wait context.Canceled", err)
	}
	if started.Load() >= int64(len(items)) {
		t.Errorf("cancellation failed: %d tasks from %d started", started.Load(), len(items))
	}
}
func TestProcess_Success(t *testing.T) {
	const limit = 4

	items := make([]string, 20)
	for i := range items {
		items[i] = fmt.Sprintf("item-%d", i)
	}

	processed := make(map[string]int)
	var mu sync.Mutex

	fn := func(ctx context.Context, item string) error {
		mu.Lock()
		processed[item]++
		mu.Unlock()
		return nil
	}

	err := Process(context.Background(), items, limit, fn)

	if err != nil {
		t.Errorf("Error: %v", err)
	}
	if len(processed) != len(items) {
		t.Error("Expected processed items to be the same length")
	}
	for _, item := range items {
		if processed[item] != 1 {
			t.Errorf("item %s running %d time(s)", item, processed[item])
		}
	}
}
