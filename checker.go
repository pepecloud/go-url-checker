package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"
)

var defaultHTTPClient = &http.Client{
	Timeout: 10 * time.Second,
}

// CheckURLs параллельно проверяет доступность переданных URL с ограничением по числу горутин.
func CheckURLs(ctx context.Context, urls []string, cfg CheckerConfig) ([]URLResult, error) {
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 10
	}
	if cfg.Concurrency > 50 {
		cfg.Concurrency = 50
	}
	if len(urls) == 0 {
		return nil, nil
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 10 * time.Second
	}

	client := *defaultHTTPClient
	client.Timeout = cfg.Timeout

	return checkURLsWithClient(ctx, &client, urls, cfg.Concurrency)
}

func checkURLsWithClient(ctx context.Context, client *http.Client, urls []string, concurrency int) ([]URLResult, error) {
	if len(urls) < concurrency {
		concurrency = len(urls)
	}

	jobs := make(chan string)
	results := make(chan URLResult)

	var wg sync.WaitGroup
	wg.Add(concurrency)

	worker := func() {
		defer wg.Done()
		for u := range jobs {
			select {
			case <-ctx.Done():
				results <- URLResult{
					URL:   u,
					Error: ctx.Err().Error(),
				}
				continue
			default:
			}

			res := checkOne(ctx, client, u)
			results <- res
		}
	}

	for i := 0; i < concurrency; i++ {
		go worker()
	}

	go func() {
		defer close(jobs)
		for _, u := range urls {
			select {
			case <-ctx.Done():
				return
			case jobs <- u:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var out []URLResult
	for r := range results {
		out = append(out, r)
	}

	// Если контекст был отменён, вернём ошибку наверх.
	if err := ctx.Err(); err != nil && !errors.Is(err, context.Canceled) {
		return out, err
	}

	return out, nil
}

func checkOne(ctx context.Context, client *http.Client, url string) URLResult {
	start := time.Now()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return URLResult{
			URL:   url,
			Error: err.Error(),
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return URLResult{
			URL:   url,
			Error: err.Error(),
		}
	}
	defer resp.Body.Close()

	var size int64
	if resp.ContentLength >= 0 {
		size = resp.ContentLength
	} else {
		n, _ := io.Copy(io.Discard, resp.Body)
		size = n
	}

	return URLResult{
		URL:           url,
		StatusCode:    resp.StatusCode,
		DurationMS:    time.Since(start).Milliseconds(),
		ContentLength: size,
	}
}

