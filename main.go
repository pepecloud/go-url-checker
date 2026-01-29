package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	colorGreen = "\033[32m"
	colorRed   = "\033[31m"
	colorReset = "\033[0m"
)

func main() {
	urlsFile := flag.String("urls", "", "Путь к файлу со списком URL (по одному в строке)")
	outputFile := flag.String("output", "", "Путь к JSON‑файлу, куда сохранить результаты проверки")
	concurrency := flag.Int("workers", 10, "Количество одновременных запросов (не более 50)")
	timeout := flag.Duration("timeout", 10*time.Second, "Таймаут одного HTTP‑запроса")

	flag.Parse()

	argsURLs := flag.Args()
	fileURLs, err := readURLsFromFile(*urlsFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Не удалось прочитать файл с URL: %v\n", err)
		os.Exit(1)
	}

	allURLs := append(fileURLs, argsURLs...)
	if len(allURLs) == 0 {
		fmt.Fprintln(os.Stderr, "Не указаны адреса для проверки.\nПередайте их через флаг -urls file.txt или в виде аргументов командной строки.")
		flag.Usage()
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := CheckerConfig{
		Concurrency: *concurrency,
		Timeout:     *timeout,
	}

	results, err := CheckURLs(ctx, allURLs, cfg)
	if err != nil && err != context.Canceled {
		fmt.Fprintf(os.Stderr, "Во время проверки произошла ошибка: %v\n", err)
	}

	printResults(results)

	if *outputFile != "" {
		if err := writeResultsJSON(*outputFile, results); err != nil {
			fmt.Fprintf(os.Stderr, "Не удалось сохранить результаты в JSON‑файл: %v\n", err)
			os.Exit(1)
		}
	}
}

func readURLsFromFile(path string) ([]string, error) {
	if path == "" {
		return nil, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var urls []string
	sc := bufio.NewScanner(f)
	// Увеличиваем лимит на длину строки на случай очень длинных URL.
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 1024*1024)

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return urls, nil
}

func printResults(results []URLResult) {
	for _, r := range results {
		statusText := "ОШИБКА"
		color := colorRed
		if r.Error == "" && r.StatusCode >= 200 && r.StatusCode < 300 {
			statusText = "OK"
			color = colorGreen
		}

		if r.Error != "" {
			fmt.Printf("%s[%s]%s %s — ошибка: %s\n", color, statusText, colorReset, r.URL, r.Error)
		} else {
			fmt.Printf("%s[%s]%s %s — статус: %d, время: %d мс, размер: %d байт\n",
				color, statusText, colorReset, r.URL, r.StatusCode, r.DurationMS, r.ContentLength)
		}
	}
}

func writeResultsJSON(path string, results []URLResult) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

