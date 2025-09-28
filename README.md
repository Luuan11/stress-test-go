# Stress Test CLI 

[![Go Version](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-Supported-blue.svg)](https://docker.com)

Um sistema CLI robusto em Go para realizar testes de carga (stress testing) em serviços web com suporte a concorrência configurável e relatórios detalhados.

### Build Local
```bash
git clone https://github.com/Luuan11/stress-test-go.git
cd stress-test-go
go build -o stress-test ./cmd/api
```

#### Teste Básico
```bash
./stress-test --url=https://httpbin.org/get --requests=100 --concurrency=5
```

#### Teste de Alta Carga
```bash
./stress-test --url=https://api.github.com --requests=5000 --concurrency=50
```

#### Via Docker
```bash
docker run ghcr.io/luuan11/stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## 📊 Exemplo de Relatório
```
========== RELATÓRIO DO TESTE DE CARGA ==========
Tempo total gasto: 2.345s
Quantidade total de requests realizados: 1000
Requests com status HTTP 200: 980

Distribuição de códigos de status HTTP:
  Status 200: 980 requests
  Status 404: 15 requests
  Status 500: 5 requests

Erros de conexão/timeout: 0
Requests por segundo: 426.44
===============================================
```

## 🏗️ Arquitetura

```
stress-test/
├── cmd/
│   └── api/
│       └── main.go           # Entry point da aplicação
├── pkg/
│   └── types/
│       └── types.go          # Tipos públicos compartilhados
├── internal/
│   ├── client/
│   │   └── client.go         # Cliente HTTP otimizado
│   ├── runner/
│   │   └── runner.go         # Executor de testes de carga
│   └── stats/
│       ├── stats.go          # Coleta de estatísticas
│       └── stats_test.go     # Testes unitários
├── go.mod                    # Módulo Go 1.22+
├── Dockerfile               # Multi-stage build otimizado
└── README.md                # Esta documentação
```

## 🐳 Docker

### Build da Imagem
```bash
docker build -t stress-test .
```

Made with 💜 by [Luan Fernando](https://www.linkedin.com/in/luan-fernando/).