package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const version = "1.0.0"

type CheckResult struct {
	URL        string `json:"url"`
	StatusCode int    `json:"status_code"`
	Status     string `json:"status"`
	LatencyMs  int64  `json:"latency_ms"`
	Healthy    bool   `json:"healthy"`
	Error      string `json:"error,omitempty"`
}

func checkURL(client *http.Client, rawURL string) CheckResult {
	target := rawURL
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		target = "https://" + target
	}

	start := time.Now()
	resp, err := client.Get(target)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		return CheckResult{
			URL:       target,
			LatencyMs: latency,
			Healthy:   false,
			Error:     err.Error(),
		}
	}
	defer resp.Body.Close()

	healthy := resp.StatusCode >= 200 && resp.StatusCode < 400
	return CheckResult{
		URL:        target,
		StatusCode: resp.StatusCode,
		Status:     http.StatusText(resp.StatusCode),
		LatencyMs:  latency,
		Healthy:    healthy,
	}
}

func main() {
	timeoutSec := flag.Int("t", 5, "Request timeout in seconds")
	jsonOutput := flag.Bool("json", false, "Output results as JSON")
	showVersion := flag.Bool("v", false, "Show version information")
	flag.Parse()

	if *showVersion {
		fmt.Printf("kping %s\n", version)
		os.Exit(0)
	}

	urls := flag.Args()
	if len(urls) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: kping [-t timeout] [-json] <url1> [url2 ...]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	client := &http.Client{
		Timeout: time.Duration(*timeoutSec) * time.Second,
	}

	results := make([]CheckResult, len(urls))
	var wg sync.WaitGroup

	for i, u := range urls {
		wg.Add(1)
		go func(idx int, target string) {
			defer wg.Done()
			results[idx] = checkURL(client, target)
		}(i, u)
	}
	wg.Wait()

	hasFailure := false
	for _, r := range results {
		if !r.Healthy {
			hasFailure = true
			break
		}
	}

	if *jsonOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(results)
	} else {
		for _, r := range results {
			if r.Error != "" {
				fmt.Printf("[FAIL] %-32s | %4dms | error: %s\n", r.URL, r.LatencyMs, r.Error)
			} else if r.Healthy {
				fmt.Printf("[ OK ] %-32s | %4dms | %d %s\n", r.URL, r.LatencyMs, r.StatusCode, r.Status)
			} else {
				fmt.Printf("[WARN] %-32s | %4dms | %d %s\n", r.URL, r.LatencyMs, r.StatusCode, r.Status)
			}
		}
	}

	if hasFailure {
		os.Exit(1)
	}
}
