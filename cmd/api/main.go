package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/luuan11/stress-test/internal/runner"
)

func validateArgs(url string, requests, concurrency int) {
	if url == "" {
		fmt.Fprintf(os.Stderr, "Erro: URL é obrigatória\n")
		flag.Usage()
		os.Exit(1)
	}

	if requests <= 0 {
		fmt.Fprintf(os.Stderr, "Erro: Número de requests deve ser maior que 0\n")
		flag.Usage()
		os.Exit(1)
	}

	if concurrency <= 0 {
		fmt.Fprintf(os.Stderr, "Erro: Concorrência deve ser maior que 0\n")
		flag.Usage()
		os.Exit(1)
	}
}

func validateConnectivity(url string) {
	fmt.Printf("Verificando conectividade com %s...\n", url)
	client := &http.Client{Timeout: 10 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro: URL inválida: %v\n", err)
		os.Exit(1)
	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro: Não foi possível conectar à URL: %v\n", err)
		os.Exit(1)
	}
	resp.Body.Close()

	fmt.Printf("Conectividade OK (Status: %d)\n\n", resp.StatusCode)
}

func main() {
	var (
		url         = flag.String("url", "", "URL do serviço a ser testado (obrigatório)")
		requests    = flag.Int("requests", 0, "Número total de requests (obrigatório)")
		concurrency = flag.Int("concurrency", 1, "Número de chamadas simultâneas")
	)

	flag.Parse()

	validateArgs(*url, *requests, *concurrency)
	validateConnectivity(*url)

	stats := runner.RunStressTest(*url, *requests, *concurrency)
	stats.PrintReport()
}
