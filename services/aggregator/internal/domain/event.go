package domain

import "errors"

var ErrDuplicateEvent = errors.New("duplicate event")

type MetricType string

const (
	MetricCommits           MetricType = "commits"
	MetricPullRequests      MetricType = "pull_requests"
	MetricReviewTimeMinutes MetricType = "review_time_minutes"
)

type ProcessedEvent struct {
	EventID     string     `json:"event_id" dynamodbav:"event_id"`
	DeveloperID string     `json:"developer_id" dynamodbav:"developer_id"`
	MetricType  MetricType `json:"metric_type" dynamodbav:"metric_type"`
	Value       float64    `json:"value" dynamodbav:"value"`
	Repository  string     `json:"repository" dynamodbav:"repository"`
	Timestamp   string     `json:"timestamp" dynamodbav:"timestamp"`
	ProcessedAt string     `json:"processed_at" dynamodbav:"processed_at"`
	ProcessorID string     `json:"processor_id" dynamodbav:"processor_id"`
}
