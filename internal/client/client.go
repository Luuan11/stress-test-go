package client

import (
	"net/http"
	"time"

	"github.com/luuan11/stress-test/pkg/types"
)

func NewHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 100,
		},
	}
}

func MakeRequest(client *http.Client, url string) types.RequestResult {
	start := time.Now()

	resp, err := client.Get(url)
	duration := time.Since(start)

	if err != nil {
		return types.RequestResult{
			Duration: duration,
			Error:    err,
		}
	}
	defer resp.Body.Close()

	return types.RequestResult{
		StatusCode: resp.StatusCode,
		Duration:   duration,
	}
}
