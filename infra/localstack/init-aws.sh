#!/bin/bash
set -e

echo "Creating SQS queues..."

awslocal sqs create-queue --queue-name raw-events-dlq
awslocal sqs create-queue --queue-name raw-events \
  --attributes '{"RedrivePolicy": "{\"deadLetterTargetArn\":\"arn:aws:sqs:us-east-1:000000000000:raw-events-dlq\",\"maxReceiveCount\":\"3\"}"}'

awslocal sqs create-queue --queue-name processed-events-dlq
awslocal sqs create-queue --queue-name processed-events \
  --attributes '{"RedrivePolicy": "{\"deadLetterTargetArn\":\"arn:aws:sqs:us-east-1:000000000000:processed-events-dlq\",\"maxReceiveCount\":\"3\"}"}'

echo "Creating DynamoDB tables..."

awslocal dynamodb create-table \
  --table-name events \
  --attribute-definitions \
    AttributeName=event_id,AttributeType=S \
    AttributeName=developer_id,AttributeType=S \
  --key-schema AttributeName=event_id,KeyType=HASH \
  --global-secondary-indexes '[
    {
      "IndexName": "developer_id-index",
      "KeySchema": [{"AttributeName": "developer_id", "KeyType": "HASH"}],
      "Projection": {"ProjectionType": "ALL"}
    }
  ]' \
  --billing-mode PAY_PER_REQUEST

awslocal dynamodb create-table \
  --table-name developer_summary \
  --attribute-definitions AttributeName=developer_id,AttributeType=S \
  --key-schema AttributeName=developer_id,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST

echo "LocalStack initialization complete!"
