#!/bin/bash
set -e

ENDPOINT=${AWS_ENDPOINT:-http://localhost:4566}
QUEUE_URL=$(aws --endpoint-url=$ENDPOINT sqs get-queue-url --queue-name raw-events --output text --query 'QueueUrl')

send_message() {
  aws --endpoint-url=$ENDPOINT sqs send-message \
    --queue-url "$QUEUE_URL" \
    --message-body "$1" > /dev/null
  echo "Sent: $1"
}

echo "=== Sending valid messages ==="

# Developer dev-001
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440001","developer_id":"dev-001","metric_type":"commits","value":5,"repository":"org/repo-alpha","timestamp":"2025-04-01T10:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440002","developer_id":"dev-001","metric_type":"commits","value":3,"repository":"org/repo-alpha","timestamp":"2025-04-02T11:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440003","developer_id":"dev-001","metric_type":"pull_requests","value":2,"repository":"org/repo-alpha","timestamp":"2025-04-03T09:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440004","developer_id":"dev-001","metric_type":"review_time_minutes","value":45,"repository":"org/repo-beta","timestamp":"2025-04-04T14:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440005","developer_id":"dev-001","metric_type":"review_time_minutes","value":30,"repository":"org/repo-beta","timestamp":"2025-04-05T16:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440015","developer_id":"dev-001","metric_type":"commits","value":2,"repository":"org/repo-gamma","timestamp":"2025-04-06T08:00:00Z"}'

# Developer dev-002
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440006","developer_id":"dev-002","metric_type":"commits","value":10,"repository":"org/repo-beta","timestamp":"2025-04-01T08:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440007","developer_id":"dev-002","metric_type":"pull_requests","value":4,"repository":"org/repo-beta","timestamp":"2025-04-02T12:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440008","developer_id":"dev-002","metric_type":"review_time_minutes","value":60,"repository":"org/repo-gamma","timestamp":"2025-04-03T15:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440009","developer_id":"dev-002","metric_type":"commits","value":7,"repository":"org/repo-gamma","timestamp":"2025-04-04T10:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440016","developer_id":"dev-002","metric_type":"pull_requests","value":1,"repository":"org/repo-alpha","timestamp":"2025-04-06T09:00:00Z"}'

# Developer dev-003
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440010","developer_id":"dev-003","metric_type":"commits","value":12,"repository":"org/repo-alpha","timestamp":"2025-04-01T09:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440011","developer_id":"dev-003","metric_type":"pull_requests","value":6,"repository":"org/repo-alpha","timestamp":"2025-04-02T13:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440012","developer_id":"dev-003","metric_type":"review_time_minutes","value":90,"repository":"org/repo-delta","timestamp":"2025-04-03T11:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440013","developer_id":"dev-003","metric_type":"commits","value":8,"repository":"org/repo-delta","timestamp":"2025-04-04T16:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440014","developer_id":"dev-003","metric_type":"pull_requests","value":3,"repository":"org/repo-delta","timestamp":"2025-04-05T10:00:00Z"}'
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440017","developer_id":"dev-003","metric_type":"review_time_minutes","value":120,"repository":"org/repo-alpha","timestamp":"2025-04-06T10:00:00Z"}'

echo ""
echo "=== Sending invalid messages (will go to DLQ after 3 retries) ==="

# Invalid: empty developer_id
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440018","developer_id":"","metric_type":"commits","value":5,"repository":"org/repo-alpha","timestamp":"2025-04-01T10:00:00Z"}'

# Invalid: negative value
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440019","developer_id":"dev-001","metric_type":"commits","value":-3,"repository":"org/repo-alpha","timestamp":"2025-04-01T10:00:00Z"}'

# Invalid: unknown metric_type
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440020","developer_id":"dev-001","metric_type":"invalid_type","value":5,"repository":"org/repo-alpha","timestamp":"2025-04-01T10:00:00Z"}'

echo ""
echo "=== Sending duplicate messages (to test idempotency) ==="

# Duplicate of event 001
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440001","developer_id":"dev-001","metric_type":"commits","value":5,"repository":"org/repo-alpha","timestamp":"2025-04-01T10:00:00Z"}'

# Duplicate of event 006
send_message '{"event_id":"550e8400-e29b-41d4-a716-446655440006","developer_id":"dev-002","metric_type":"commits","value":10,"repository":"org/repo-beta","timestamp":"2025-04-01T08:00:00Z"}'

echo ""
echo "Seed complete! Sent 22 messages (17 valid + 3 invalid + 2 duplicates)"
