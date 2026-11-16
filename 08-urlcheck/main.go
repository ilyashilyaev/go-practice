package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"
)

func main() {
	workers := flag.Int("workers", 8, "макс. одновременных запросов")
	timeout := flag.Duration("timeout", 5*time.Second, "таймаут на запрос")
	flag.Parse()

	urls, err := readURLs(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "read urls:", err)
		os.Exit(1)
	}

	// Ctrl+C отменяет ctx -> все запросы прекращаются, выводим что успели.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	c := &Checker{
		Client:  &http.Client{},
		Workers: *workers,
		Timeout: *timeout,
	}
	results := c.Check(ctx, urls)

	for _, r := range results {
		if r.Err != nil {
			fmt.Printf("%-45s ERR  %v\n", r.URL, r.Err)
			continue
		}
		fmt.Printf("%-45s %-3d  %v\n", r.URL, r.Status, r.Duration.Round(time.Millisecond))
	}

	s := Summarize(results)
	fmt.Printf("\ntotal=%d ok=%d failed=%d avg=%v\n",
		s.Total, s.OK, s.Failed, s.AvgTime.Round(time.Millisecond))
}

// readURLs читает файл (или stdin, если path пустой): один URL на строку,
// пустые строки пропускает.
func readURLs(path string) ([]string, error) {
	f := os.Stdin
	if path != "" {
		opened, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer func() { _ = opened.Close() }()
		f = opened
	}

	var urls []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" {
			urls = append(urls, line)
		}
	}
	return urls, sc.Err()
}
