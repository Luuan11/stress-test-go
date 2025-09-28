package runner

import (
	"fmt"
	"sync"

	"github.com/luuan11/stress-test/internal/client"
	"github.com/luuan11/stress-test/internal/stats"
	"github.com/luuan11/stress-test/pkg/types"
)

func RunStressTest(url string, totalRequests, concurrency int) *stats.TestStats {
	testStats := stats.New()
	semaphore := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	httpClient := client.NewHTTPClient()

	fmt.Printf("Iniciando teste de carga...\n")
	fmt.Printf("URL: %s\n", url)
	fmt.Printf("Total de requests: %d\n", totalRequests)
	fmt.Printf("Concorrência: %d\n", concurrency)
	fmt.Println("----------------------------------------")

	results := make(chan types.RequestResult, totalRequests)

	go func() {
		for result := range results {
			testStats.AddResult(result)
		}
	}()

	for i := 0; i < totalRequests; i++ {
		wg.Add(1)
		go func(requestNum int) {
			defer wg.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			result := client.MakeRequest(httpClient, url)
			results <- result

			if (requestNum+1)%100 == 0 || requestNum+1 == totalRequests {
				fmt.Printf("Progresso: %d/%d requests completados\n", requestNum+1, totalRequests)
			}
		}(i)
	}

	wg.Wait()
	close(results)

	testStats.Finish()
	return testStats
}
