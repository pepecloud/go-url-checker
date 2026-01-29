package main

import "time"

// URLResult хранит сводную информацию о результате проверки одного URL.
type URLResult struct {
	URL           string `json:"url"`
	StatusCode    int    `json:"status_code"`
	DurationMS    int64  `json:"duration_ms"`    // время ответа в миллисекундах
	ContentLength int64  `json:"content_length"` // размер тела ответа в байтах
	Error         string `json:"error,omitempty"`
}

// CheckerConfig описывает настройки параллельной проверки URL.
type CheckerConfig struct {
	Concurrency int
	Timeout     time.Duration
}

