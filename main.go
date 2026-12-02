package main

import (
	"fmt"
	"net/http"
	"time"
)

type CheckResult struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}

type Checker interface {
	Check(url string) CheckResult
}

type HTTPChecker struct {
	Client *http.Client
}

func (h HTTPChecker) Check(url string) CheckResult {
	start := time.Now()

	resp, err := h.Client.Get(url)

	duration := time.Since(start)

	if err != nil {
		return CheckResult{
			URL:      url,
			Duration: duration,
			Err:      err,
		}
	}

	defer resp.Body.Close()

	return CheckResult{
		URL:        url,
		StatusCode: resp.StatusCode,
		Duration:   duration,
		Err:        nil,
	}
}

func main() {
	urls := []string{
		"https://go.dev",
		"https://github.com",
		"https://google.com",
		"https://httpbin.org/status/404",
		"https://example.invalid",
	}

	var checker Checker = HTTPChecker{
		Client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}

	fmt.Println("HTTP URL Health Checker")

	for _, url := range urls {
		result := checker.Check(url)

		if result.Err != nil {
			fmt.Printf("%s | Error: %v | Time: %v\n",
				result.URL, result.Err, result.Duration)
		} else {
			fmt.Printf("%s | Status: %d | Time: %v\n",
				result.URL, result.StatusCode, result.Duration)
		}
	}
}
