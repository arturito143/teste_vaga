# Developer Metrics Pipeline

Pipeline assíncrono e orientado a eventos para ingestão, validação e agregação de métricas de produtividade de desenvolvedores (commits, pull requests, tempo de review).

## Arquitetura

```
[SQS: raw-events] → [Processor] → [SQS: processed-events] → [Aggregator] → [DynamoDB]
                                                                                  ↓
                                                                         [API REST de consulta]
```

| Componente | Descrição |
|------------|-----------|
| **LocalStack** | Container com SQS + DynamoDB |
| **Processor** | Consome da fila `raw-events`, valida, enriquece e publica na fila `processed-events` |
| **Aggregator** | Consome da fila `processed-events`, agrega métricas, persiste no DynamoDB e expõe API REST |

## Pré-requisitos

- [Docker](https://docs.docker.com/get-docker/) e [Docker Compose](https://docs.docker.com/compose/install/)
- [AWS CLI](https://aws.amazon.com/cli/) (apenas para o script de seed)

## Como Rodar

### 1. Subir todos os serviços

```bash
docker-compose up --build
```

Isso irá iniciar:
- **LocalStack** (SQS + DynamoDB) na porta 4566
- **Processor** (worker pool com 5 workers)
- **Aggregator** (API REST na porta 8080)

As filas SQS e tabelas DynamoDB são criadas automaticamente no startup do LocalStack.

### 2. Enviar dados de teste

Em outro terminal:

```bash
chmod +x scripts/seed.sh
./scripts/seed.sh
```

O script envia 22 mensagens:
- 17 mensagens válidas (3 desenvolvedores, diversos tipos de métrica)
- 3 mensagens inválidas (vão para DLQ após 3 tentativas)
- 2 mensagens duplicadas (testam idempotência do Aggregator)

### 3. Consultar a API

```bash
# Health check
curl http://localhost:8080/health

# Eventos de um desenvolvedor
curl http://localhost:8080/metrics/dev-001

# Resumo agregado de um desenvolvedor
curl http://localhost:8080/metrics/dev-001/summary
```

Exemplo de resposta do summary:

```json
{
  "developer_id": "dev-001",
  "total_commits": 10,
  "total_pull_requests": 2,
  "avg_review_time_minutes": 37.5,
  "events_processed": 6,
  "last_activity": "2025-04-06T08:00:00Z"
}
```

## Como Testar

### Testes Unitários

```bash
# Processor
cd services/processor && go test ./... -v

# Aggregator
cd services/aggregator && go test ./... -v
```

### Verificar DLQ (mensagens inválidas)

```bash
aws --endpoint-url=http://localhost:4566 sqs get-queue-attributes \
  --queue-name raw-events-dlq \
  --attribute-names ApproximateNumberOfMessages
```

## Estrutura do Projeto

```
├── services/
│   ├── processor/
│   │   ├── cmd/main.go                    # Entry point
│   │   ├── internal/
│   │   │   ├── domain/                    # Entidades e regras de validação
│   │   │   ├── usecase/                   # Orquestração: validar, enriquecer, publicar
│   │   │   └── infra/
│   │   │       ├── queue/                 # Adapters SQS (consumer + publisher)
│   │   │       ├── worker/                # Worker pool configurável
│   │   │       └── config/                # Configuração via variáveis de ambiente
│   │   ├── Dockerfile
│   │   └── go.mod
│   └── aggregator/
│       ├── cmd/main.go                    # Entry point
│       ├── internal/
│       │   ├── domain/                    # Entidades e regras de agregação
│       │   ├── usecase/                   # Orquestração: consumir, agregar, persistir
│       │   └── infra/
│       │       ├── queue/                 # Adapter SQS (consumer)
│       │       ├── repository/            # Adapter DynamoDB
│       │       ├── api/                   # Handlers HTTP (REST API)
│       │       └── config/                # Configuração via variáveis de ambiente
│       ├── Dockerfile
│       └── go.mod
├── infra/
│   └── localstack/
│       └── init-aws.sh                    # Criação automática de filas e tabelas
├── scripts/
│   └── seed.sh                            # Dados de teste
├── docker-compose.yml
└── README.md
```

## Variáveis de Ambiente

### Processor

| Variável | Padrão | Descrição |
|----------|--------|-----------|
| `AWS_ENDPOINT` | `http://localhost:4566` | Endpoint do LocalStack |
| `AWS_REGION` | `us-east-1` | Região AWS |
| `RAW_EVENTS_QUEUE` | `raw-events` | Nome da fila de entrada |
| `PROCESSED_EVENTS_QUEUE` | `processed-events` | Nome da fila de saída |
| `WORKER_COUNT` | `5` | Número de workers concorrentes |
| `PROCESSOR_ID` | `processor-instance-1` | Identificador da instância |

### Aggregator

| Variável | Padrão | Descrição |
|----------|--------|-----------|
| `AWS_ENDPOINT` | `http://localhost:4566` | Endpoint do LocalStack |
| `AWS_REGION` | `us-east-1` | Região AWS |
| `PROCESSED_EVENTS_QUEUE` | `processed-events` | Nome da fila de entrada |
| `EVENTS_TABLE` | `events` | Nome da tabela de eventos |
| `DEVELOPER_SUMMARY_TABLE` | `developer_summary` | Nome da tabela de sumários |
| `API_PORT` | `8080` | Porta da API REST |

## Decisões Técnicas

- **Clean Architecture**: Separação clara entre domain (regras de negócio), usecase (orquestração) e infra (adapters AWS, HTTP)
- **Worker Pool**: Pool de goroutines configurável para processamento concorrente no Processor
- **Graceful Shutdown**: Ambos os serviços capturam SIGINT/SIGTERM, drenam workers e encerram conexões
- **Idempotência**: Aggregator usa conditional write no DynamoDB (`attribute_not_exists`) para evitar duplicação
- **Retry com Backoff Exponencial**: Publisher implementa retry com backoff ao publicar mensagens
- **Logs Estruturados**: JSON com correlação por `event_id` usando `log/slog`
- **Multi-stage Dockerfile**: Imagem final `scratch` para tamanho mínimo
- **Agregação Incremental**: Sumário do desenvolvedor atualizado atomicamente a cada evento usando `ADD` do DynamoDB

## API REST

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| `GET` | `/health` | Health check (verifica SQS e DynamoDB) |
| `GET` | `/metrics/:developer_id` | Lista eventos de um desenvolvedor |
| `GET` | `/metrics/:developer_id/summary` | Resumo agregado do desenvolvedor |
