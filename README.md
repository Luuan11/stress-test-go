# Estrutura Organizada do Projeto

## Nova Organização

```
stress-test/
├── main.go                    # Ponto de entrada da aplicação
├── go.mod                     # Módulo Go
├── go.sum                     # Checksums das dependências
├── Dockerfile                 # Containerização
├── README.md                  # Documentação
├── pkg/                       # Pacotes públicos
│   └── types/
│       └── types.go           # Tipos compartilhados
└── internal/                  # Pacotes privados
    ├── client/
    │   └── client.go          # Cliente HTTP
    ├── runner/
    │   └── runner.go          # Executor do teste
    └── stats/
        └── stats.go           # Estatísticas do teste
```

## Responsabilidades dos Pacotes

### main.go
- Parsing de argumentos CLI
- Validação de parâmetros
- Verificação de conectividade
- Coordenação da execução

### pkg/types
- Definição de tipos compartilhados
- Interfaces públicas

### internal/client
- Configuração do cliente HTTP
- Execução de requisições individuais
- Tratamento de timeouts

### internal/stats
- Coleta de estatísticas
- Thread-safe operations
- Geração de relatórios

### internal/runner
- Coordenação do teste de carga
- Controle de concorrência
- Gerenciamento de goroutines

## Benefícios da Nova Estrutura

1. **Separação de responsabilidades**: Cada pacote tem uma função específica
2. **Reutilização de código**: Componentes podem ser reutilizados
3. **Testabilidade**: Cada pacote pode ser testado independentemente
4. **Manutenibilidade**: Código mais organizado e fácil de manter
5. **Escalabilidade**: Fácil adicionar novas funcionalidades