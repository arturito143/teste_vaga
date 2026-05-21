package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type MetricType string

const (
	MetricCommits           MetricType = "commits"
	MetricPullRequests      MetricType = "pull_requests"
	MetricReviewTimeMinutes MetricType = "review_time_minutes"
)

type RawEvent struct {
	EventID     string     `json:"event_id"`
	DeveloperID string     `json:"developer_id"`
	MetricType  MetricType `json:"metric_type"`
	Value       float64    `json:"value"`
	Repository  string     `json:"repository"`
	Timestamp   string     `json:"timestamp"`
}

type ProcessedEvent struct {
	EventID     string     `json:"event_id"`
	DeveloperID string     `json:"developer_id"`
	MetricType  MetricType `json:"metric_type"`
	Value       float64    `json:"value"`
	Repository  string     `json:"repository"`
	Timestamp   string     `json:"timestamp"`
	ProcessedAt string     `json:"processed_at"`
	ProcessorID string     `json:"processor_id"`
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

func Validate(e *RawEvent) error {
	if e.EventID == "" {
		return &ValidationError{Field: "event_id", Message: "is required"}
	}
	if _, err := uuid.Parse(e.EventID); err != nil {
		return &ValidationError{Field: "event_id", Message: "must be a valid UUID"}
	}

	if e.DeveloperID == "" {
		return &ValidationError{Field: "developer_id", Message: "is required and cannot be empty"}
	}

	switch e.MetricType {
	case MetricCommits, MetricPullRequests, MetricReviewTimeMinutes:
	default:
		return &ValidationError{Field: "metric_type", Message: "must be one of: commits, pull_requests, review_time_minutes"}
	}

	if e.Value < 0 {
		return &ValidationError{Field: "value", Message: "must be >= 0"}
	}
	if e.MetricType == MetricReviewTimeMinutes && e.Value > 1440 {
		return &ValidationError{Field: "value", Message: "for review_time_minutes must be <= 1440"}
	}

	if e.Timestamp == "" {
		return &ValidationError{Field: "timestamp", Message: "is required"}
	}
	t, err := time.Parse(time.RFC3339, e.Timestamp)
	if err != nil {
		return &ValidationError{Field: "timestamp", Message: "must be a valid RFC3339 timestamp"}
	}
	if t.After(time.Now()) {
		return &ValidationError{Field: "timestamp", Message: "cannot be a future date"}
	}

	return nil
}

func Enrich(raw *RawEvent, processorID string) *ProcessedEvent {
	return &ProcessedEvent{
		EventID:     raw.EventID,
		DeveloperID: raw.DeveloperID,
		MetricType:  raw.MetricType,
		Value:       raw.Value,
		Repository:  raw.Repository,
		Timestamp:   raw.Timestamp,
		ProcessedAt: time.Now().UTC().Format(time.RFC3339),
		ProcessorID: processorID,
	}
}
