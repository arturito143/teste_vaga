---
name: testing-metrics-pipeline
description: End-to-end test the Developer Metrics Pipeline (Processor + Aggregator services). Use when verifying pipeline changes, SQS message processing, DynamoDB persistence, or API endpoints.
---

# Testing the Developer Metrics Pipeline

## Architecture
- **Processor**: Consumes from `raw-events` SQS queue, validates, enriches, publishes to `processed-events`
- **Aggregator**: Consumes from `processed-events`, persists to DynamoDB (events + developer_summary tables), exposes REST API on port 8080
- **LocalStack**: Emulates SQS + DynamoDB on port 4566

## Prerequisites
- Docker and docker-compose installed
- AWS CLI installed (for seed script and DLQ checks)
- No real AWS credentials needed — LocalStack uses dummy values

## Test Procedure

### 1. Start Infrastructure
```bash
cd /path/to/teste_vaga
docker-compose up --build -d
```
Wait ~15-20s for LocalStack init script to create queues/tables and for services to connect.

### 2. Verify Health
```bash
curl -s http://localhost:8080/health
# Expected: {"status":"healthy","sqs":true,"dynamodb":true}
```

### 3. Send Seed Data
The seed script requires AWS env vars when run from host (outside Docker):
```bash
AWS_DEFAULT_REGION=us-east-1 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test bash scripts/seed.sh
```
This sends 22 messages: 17 valid, 3 invalid, 2 duplicates.

### 4. Wait for Processing
Wait ~15s after seed for valid messages to be processed through both services.

### 5. Verify API Responses
```bash
# Summary endpoints
curl -s http://localhost:8080/metrics/dev-001/summary
curl -s http://localhost:8080/metrics/dev-002/summary
curl -s http://localhost:8080/metrics/dev-003/summary

# Events list
curl -s http://localhost:8080/metrics/dev-001

# 404 for non-existent developer
curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/metrics/dev-999/summary
```

### 6. Verify DLQ (Timing-Sensitive)
DLQ delivery requires ~60s because invalid messages must be received `maxReceiveCount=3` times with visibility timeout between each attempt.
```bash
AWS_DEFAULT_REGION=us-east-1 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test \
  aws --endpoint-url=http://localhost:4566 sqs get-queue-attributes \
  --queue-url http://sqs.us-east-1.localhost.localstack.cloud:4566/000000000000/raw-events-dlq \
  --attribute-names ApproximateNumberOfMessages
# Expected: "ApproximateNumberOfMessages": "3"
```

### 7. Cleanup
```bash
docker-compose down -v
```

## Expected Values (from seed.sh)

| Developer | Commits | PRs | Avg Review (min) | Events | Last Activity |
|-----------|---------|-----|-------------------|--------|---------------|
| dev-001   | 10      | 2   | 37.5              | 6      | 2025-04-06T08:00:00Z |
| dev-002   | 17      | 5   | 60                | 5      | 2025-04-06T09:00:00Z |
| dev-003   | 20      | 9   | 105               | 6      | 2025-04-06T10:00:00Z |

## Key Gotchas
- **Startup race**: Services may start before LocalStack creates queues. Both services have a retry loop (30 attempts, 2s apart) to handle this, but it might take up to 60s for services to be fully ready.
- **DLQ timing**: Don't check DLQ immediately after seeding — wait at least 60s for SQS to cycle through receive attempts.
- **Idempotency check**: The seed sends 2 duplicate messages. Verify totals are NOT inflated (e.g., dev-001 commits should be 10, not 15).
- **docker-compose.yml version warning**: The `version` attribute is obsolete and produces a warning — this is cosmetic and can be ignored.

## Devin Secrets Needed
None — LocalStack uses dummy AWS credentials (`test`/`test`).
