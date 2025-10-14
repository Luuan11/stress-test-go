# Stress Test CLI

[![Go Version](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-Supported-blue.svg)](https://docker.com)

### Sistema CLI para Testes de Carga

<img width="1920" height="1080" alt="stress" src="https://github.com/user-attachments/assets/9d2785b9-a7a9-467f-a1cc-770cd7bde652" />

### 💬 Sobre: 
Ferramenta de linha de comando que permite testar a performance de APIs e serviços web realizando múltiplas requisições simultâneas e gerando relatórios detalhados com:
```plaintext
- Tempo total de execução
- Quantidade de requests realizados
- Distribuição de códigos de status HTTP (200, 404, 500, etc.)
- Requests por segundo (RPS)
- Erros de conexão/timeout
```

### ✨ Executando:

#### Via Docker (Recomendado):
```shell
❯ docker run --rm ghcr.io/luuan11/stress-test --url=https://httpbin.org/get --requests=100 --concurrency=10
```

#### Via binário local:
```shell
❯ ./stress-test --url=https://api.example.com --requests=1000 --concurrency=20
```

#### Parâmetros disponíveis:
```plaintext
--url         URL do serviço a ser testado (obrigatório)
--requests    Número total de requests (obrigatório) 
--concurrency Número de chamadas simultâneas (padrão: 1)
```

#### Exemplo de uso:
```plaintext
./stress-test --url=https://jsonplaceholder.typicode.com/posts/1 --requests=500 --concurrency=15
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

## 🚀 Instalação

    - Clonar repositório 
    $ git clone https://github.com/Luuan11/stress-test-go.git 

    - Instalar dependências
    $ go mod tidy

    - Compilar projeto
    $ go build -o stress-test ./cmd/api

    - Executar
    $ ./stress-test --help

---

Made with 💜 by [Luan Fernando](https://www.linkedin.com/in/luan-fernando/).
