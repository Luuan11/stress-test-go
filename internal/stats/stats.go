package stats

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/luuan11/stress-test/pkg/types"
)

type TestStats struct {
	TotalRequests int64
	StatusCodes   map[int]int64
	TotalDuration time.Duration
	StartTime     time.Time
	EndTime       time.Time
	Errors        int64
	mutex         sync.Mutex
}

func New() *TestStats {
	return &TestStats{
		StartTime:   time.Now(),
		StatusCodes: make(map[int]int64),
	}
}

func (s *TestStats) AddResult(result types.RequestResult) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	atomic.AddInt64(&s.TotalRequests, 1)

	if result.Error != nil {
		atomic.AddInt64(&s.Errors, 1)
		return
	}

	if s.StatusCodes == nil {
		s.StatusCodes = make(map[int]int64)
	}
	s.StatusCodes[result.StatusCode]++
}

func (s *TestStats) Finish() {
	s.EndTime = time.Now()
	s.TotalDuration = s.EndTime.Sub(s.StartTime)
}

func (s *TestStats) PrintReport() {
	fmt.Println("\n========== RELATÓRIO DO TESTE DE CARGA ==========")
	fmt.Printf("Tempo total gasto: %v\n", s.TotalDuration)
	fmt.Printf("Quantidade total de requests realizados: %d\n", s.TotalRequests)

	if s.StatusCodes != nil {
		if count, exists := s.StatusCodes[200]; exists {
			fmt.Printf("Requests com status HTTP 200: %d\n", count)
		} else {
			fmt.Printf("Requests com status HTTP 200: 0\n")
		}

		fmt.Println("\nDistribuição de códigos de status HTTP:")
		for status, count := range s.StatusCodes {
			fmt.Printf("  Status %d: %d requests\n", status, count)
		}
	}

	if s.Errors > 0 {
		fmt.Printf("Erros de conexão/timeout: %d\n", s.Errors)
	}

	if s.TotalRequests > 0 && s.TotalDuration > 0 {
		rps := float64(s.TotalRequests) / s.TotalDuration.Seconds()
		fmt.Printf("Requests por segundo: %.2f\n", rps)
	}
	fmt.Println("===============================================")
}
