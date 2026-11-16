package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func testChecker(workers int, timeout time.Duration) *Checker {
	return &Checker{Client: &http.Client{}, Workers: workers, Timeout: timeout}
}

// Результаты должны идти в порядке входного среза, с правильными статусами.
func TestCheckPreservesOrderAndStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(http.StatusOK)
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
		case "/boom":
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	urls := []string{srv.URL + "/ok", srv.URL + "/missing", srv.URL + "/boom"}
	got := testChecker(4, time.Second).Check(context.Background(), urls)

	if len(got) != len(urls) {
		t.Fatalf("len = %d, want %d", len(got), len(urls))
	}
	wantStatus := []int{200, 404, 500}
	for i, r := range got {
		if r.URL != urls[i] {
			t.Errorf("results[%d].URL = %q, want %q (порядок нарушен)", i, r.URL, urls[i])
		}
		if r.Err != nil {
			t.Errorf("results[%d].Err = %v, want nil", i, r.Err)
		}
		if r.Status != wantStatus[i] {
			t.Errorf("results[%d].Status = %d, want %d", i, r.Status, wantStatus[i])
		}
	}
}

// -workers=N должен ограничивать число одновременных запросов.
func TestCheckLimitsWorkers(t *testing.T) {
	const workers = 3
	var active, maxSeen int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := atomic.AddInt32(&active, 1)
		for {
			m := atomic.LoadInt32(&maxSeen)
			if n <= m || atomic.CompareAndSwapInt32(&maxSeen, m, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		atomic.AddInt32(&active, -1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	urls := make([]string, 12)
	for i := range urls {
		urls[i] = srv.URL
	}
	testChecker(workers, time.Second).Check(context.Background(), urls)

	if got := atomic.LoadInt32(&maxSeen); got > workers {
		t.Errorf("макс одновременных = %d, want <= %d", got, workers)
	}
}

// Отмена ctx должна быстро прекратить все запросы.
func TestCheckCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	urls := []string{srv.URL, srv.URL, srv.URL}
	start := time.Now()
	got := testChecker(2, 5*time.Second).Check(ctx, urls)

	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Check занял %v — отмена не сработала", elapsed)
	}
	for i, r := range got {
		if r.Err == nil {
			t.Errorf("results[%d].Err = nil, ждали ошибку отмены", i)
		}
	}
}

func TestSummarize(t *testing.T) {
	results := []Result{
		{Status: 200, Duration: 10 * time.Millisecond},
		{Status: 404, Duration: 20 * time.Millisecond},
		{Err: context.DeadlineExceeded, Duration: 30 * time.Millisecond},
	}
	s := Summarize(results)
	if s.Total != 3 {
		t.Errorf("Total = %d, want 3", s.Total)
	}
	if s.OK != 1 {
		t.Errorf("OK = %d, want 1", s.OK)
	}
	if s.Failed != 2 {
		t.Errorf("Failed = %d, want 2", s.Failed)
	}
	if want := 20 * time.Millisecond; s.AvgTime != want {
		t.Errorf("AvgTime = %v, want %v", s.AvgTime, want)
	}
}
