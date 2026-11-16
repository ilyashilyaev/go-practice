// Package main — утилита: читает список URL и параллельно проверяет доступность.
//
// Задание 8: пул воркеров + context + таймауты. Вывод — в порядке входных строк,
// отмена по Ctrl+C прекращает все запросы, в конце — статистика.
package main

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Result — исход проверки одного URL.
type Result struct {
	URL      string
	Status   int           // HTTP-код; 0 если запрос не удался
	Err      error         // nil при успехе
	Duration time.Duration // сколько занял запрос
}

// Checker проверяет список URL параллельно.
type Checker struct {
	Client  *http.Client
	Workers int           // максимум одновременных запросов
	Timeout time.Duration // таймаут на каждый запрос
}

// checkOne делает один GET с персональным таймаутом и возвращает Result.
// Таймаут навешивается через context.WithTimeout поверх переданного ctx:
// отмена родителя (Ctrl+C) тоже прервёт запрос.
func (c *Checker) checkOne(ctx context.Context, url string) Result {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{URL: url, Err: err, Duration: time.Since(start)}
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return Result{URL: url, Err: err, Duration: time.Since(start)}
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	return Result{URL: url, Status: resp.StatusCode, Duration: time.Since(start)}
}

// Check проверяет все urls через пул из c.Workers горутин и возвращает
// результаты В ПОРЯДКЕ ВХОДНОГО СРЕЗА (хотя запросы финишируют вразнобой).
//
// Порядок держится за счёт записи в results[idx]: каждый индекс трогает ровно
// одна горутина, пересечения нет — Mutex не нужен. close(jobs) завершает range
// во всех воркерах, поэтому утечки горутин нет.
func (c *Checker) Check(ctx context.Context, urls []string) []Result {
	results := make([]Result, len(urls))
	type job struct {
		idx int
		url string
	}
	jobs := make(chan job)
	var wg sync.WaitGroup
	for i := 0; i < c.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				results[j.idx] = c.checkOne(ctx, j.url)
			}
		}()
	}
	for i, u := range urls {
		jobs <- job{i, u}
	}
	close(jobs)
	wg.Wait()
	return results
}

// Stats — итоговая статистика по результатам.
type Stats struct {
	Total   int
	OK      int           // Err == nil && Status < 400
	Failed  int           // всё остальное
	AvgTime time.Duration // среднее Duration по всем результатам
}

// Summarize сворачивает срез результатов в одну сводку (reduce, не map):
// OK при Err == nil && Status < 400, иначе Failed; AvgTime — среднее Duration.
func Summarize(results []Result) Stats {
	s := Stats{Total: len(results)}
	var sum time.Duration
	for _, r := range results {
		if r.Err == nil && r.Status < 400 {
			s.OK++ // счётчик, не статус
		} else {
			s.Failed++
		}
		sum += r.Duration // копим сумму
	}
	if len(results) > 0 {
		s.AvgTime = sum / time.Duration(len(results)) // среднее — в конце
	}
	return s
}
