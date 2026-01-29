package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckOne_OK(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hello"))
	}))
	t.Cleanup(ts.Close)

	client := &http.Client{Timeout: 2 * time.Second}

	res := checkOne(context.Background(), client, ts.URL)
	if res.Error != "" {
		t.Fatalf("expected no error, got %q", res.Error)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.StatusCode)
	}
	if res.ContentLength != 5 {
		t.Fatalf("expected size 5, got %d", res.ContentLength)
	}
	if res.DurationMS < 0 {
		t.Fatalf("expected non-negative duration, got %d", res.DurationMS)
	}
}

func TestCheckURLs_WithTimeout_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(ts.Close)

	ctx := context.Background()
	cfg := CheckerConfig{Concurrency: 2, Timeout: 50 * time.Millisecond}
	results, err := CheckURLs(ctx, []string{ts.URL}, cfg)
	if err != nil {
		t.Fatalf("expected no top-level error, got %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Error == "" {
		t.Fatalf("expected timeout error, got empty error")
	}
}

func TestCheckURLs_CanceledContext(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(ts.Close)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cfg := CheckerConfig{Concurrency: 2, Timeout: 2 * time.Second}
	results, err := CheckURLs(ctx, []string{ts.URL, ts.URL}, cfg)
	// Тут допустимы оба варианта: часть задач даже не начнётся, но функция должна завершиться.
	if err != nil && err != context.Canceled {
		t.Fatalf("expected nil or context.Canceled, got %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("expected at least one result, got 0")
	}
}

