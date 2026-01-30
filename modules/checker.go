package modules

import (
	"fmt"
	"net/http"
	"time"
)

type CheckResult struct {
	URL          string
	Success      bool
	StatusCode   int
	ResponseTime time.Duration
	Error        string
}

func CheckURL(url string, timeout int) CheckResult {
	start := time.Now()

	client := &http.Client{
		Timeout: time.Duration(timeout) * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return CheckResult{
			URL:     url,
			Success: false,
			Error:   fmt.Sprintf("Ошибка создания запроса: %v", err),
		}
	}

	req.Header.Set("User-Agent", "URL-Checker/1.0")

	resp, err := client.Do(req)
	responseTime := time.Since(start)

	if err != nil {
		return CheckResult{
			URL:          url,
			Success:      false,
			ResponseTime: responseTime,
			Error:        fmt.Sprintf("Ошибка подключения: %v", err),
		}
	}
	defer resp.Body.Close()

	success := resp.StatusCode >= 200 && resp.StatusCode < 400

	return CheckResult{
		URL:          url,
		Success:      success,
		StatusCode:   resp.StatusCode,
		ResponseTime: responseTime,
		Error:        "",
	}
}

func CheckAll(urls []string, timeout int) []CheckResult {
	results := make([]CheckResult, len(urls))

	for i, url := range urls {
		results[i] = CheckURL(url, timeout)
	}

	return results
}
