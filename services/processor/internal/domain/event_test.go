package domain

import (
	"testing"
)

func validEvent() *RawEvent {
	return &RawEvent{
		EventID:     "550e8400-e29b-41d4-a716-446655440001",
		DeveloperID: "dev-001",
		MetricType:  MetricCommits,
		Value:       5,
		Repository:  "org/repo-alpha",
		Timestamp:   "2025-04-01T10:00:00Z",
	}
}

func TestValidate_ValidEvent(t *testing.T) {
	event := validEvent()
	if err := Validate(event); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestValidate_EmptyEventID(t *testing.T) {
	event := validEvent()
	event.EventID = ""
	err := Validate(event)
	if err == nil {
		t.Fatal("expected error for empty event_id")
	}
	vErr, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", err)
	}
	if vErr.Field != "event_id" {
		t.Errorf("expected field 'event_id', got '%s'", vErr.Field)
	}
}

func TestValidate_InvalidUUID(t *testing.T) {
	event := validEvent()
	event.EventID = "not-a-uuid"
	err := Validate(event)
	if err == nil {
		t.Fatal("expected error for invalid UUID")
	}
	vErr, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", err)
	}
	if vErr.Field != "event_id" {
		t.Errorf("expected field 'event_id', got '%s'", vErr.Field)
	}
}

func TestValidate_EmptyDeveloperID(t *testing.T) {
	event := validEvent()
	event.DeveloperID = ""
	err := Validate(event)
	if err == nil {
		t.Fatal("expected error for empty developer_id")
	}
	vErr := err.(*ValidationError)
	if vErr.Field != "developer_id" {
		t.Errorf("expected field 'developer_id', got '%s'", vErr.Field)
	}
}

func TestValidate_InvalidMetricType(t *testing.T) {
	event := validEvent()
	event.MetricType = "invalid_type"
	err := Validate(event)
	if err == nil {
		t.Fatal("expected error for invalid metric_type")
	}
	vErr := err.(*ValidationError)
	if vErr.Field != "metric_type" {
		t.Errorf("expected field 'metric_type', got '%s'", vErr.Field)
	}
}

func TestValidate_NegativeValue(t *testing.T) {
	event := validEvent()
	event.Value = -1
	err := Validate(event)
	if err == nil {
		t.Fatal("expected error for negative value")
	}
	vErr := err.(*ValidationError)
	if vErr.Field != "value" {
		t.Errorf("expected field 'value', got '%s'", vErr.Field)
	}
}

func TestValidate_ReviewTimeExceedsMax(t *testing.T) {
	event := validEvent()
	event.MetricType = MetricReviewTimeMinutes
	event.Value = 1441
	err := Validate(event)
	if err == nil {
		t.Fatal("expected error for review_time > 1440")
	}
	vErr := err.(*ValidationError)
	if vErr.Field != "value" {
		t.Errorf("expected field 'value', got '%s'", vErr.Field)
	}
}

func TestValidate_ReviewTimeAtMax(t *testing.T) {
	event := validEvent()
	event.MetricType = MetricReviewTimeMinutes
	event.Value = 1440
	if err := Validate(event); err != nil {
		t.Errorf("expected no error for review_time = 1440, got %v", err)
	}
}

func TestValidate_ZeroValue(t *testing.T) {
	event := validEvent()
	event.Value = 0
	if err := Validate(event); err != nil {
		t.Errorf("expected no error for value = 0, got %v", err)
	}
}

func TestValidate_EmptyTimestamp(t *testing.T) {
	event := validEvent()
	event.Timestamp = ""
	err := Validate(event)
	if err == nil {
		t.Fatal("expected error for empty timestamp")
	}
	vErr := err.(*ValidationError)
	if vErr.Field != "timestamp" {
		t.Errorf("expected field 'timestamp', got '%s'", vErr.Field)
	}
}

func TestValidate_InvalidTimestamp(t *testing.T) {
	event := validEvent()
	event.Timestamp = "not-a-timestamp"
	err := Validate(event)
	if err == nil {
		t.Fatal("expected error for invalid timestamp")
	}
	vErr := err.(*ValidationError)
	if vErr.Field != "timestamp" {
		t.Errorf("expected field 'timestamp', got '%s'", vErr.Field)
	}
}

func TestValidate_FutureTimestamp(t *testing.T) {
	event := validEvent()
	event.Timestamp = "2099-12-31T23:59:59Z"
	err := Validate(event)
	if err == nil {
		t.Fatal("expected error for future timestamp")
	}
	vErr := err.(*ValidationError)
	if vErr.Field != "timestamp" {
		t.Errorf("expected field 'timestamp', got '%s'", vErr.Field)
	}
}

func TestValidate_AllMetricTypes(t *testing.T) {
	types := []MetricType{MetricCommits, MetricPullRequests, MetricReviewTimeMinutes}
	for _, mt := range types {
		event := validEvent()
		event.MetricType = mt
		if err := Validate(event); err != nil {
			t.Errorf("expected no error for metric_type %s, got %v", mt, err)
		}
	}
}

func TestEnrich(t *testing.T) {
	raw := validEvent()
	processorID := "processor-test-1"

	enriched := Enrich(raw, processorID)

	if enriched.EventID != raw.EventID {
		t.Errorf("expected event_id %s, got %s", raw.EventID, enriched.EventID)
	}
	if enriched.DeveloperID != raw.DeveloperID {
		t.Errorf("expected developer_id %s, got %s", raw.DeveloperID, enriched.DeveloperID)
	}
	if enriched.MetricType != raw.MetricType {
		t.Errorf("expected metric_type %s, got %s", raw.MetricType, enriched.MetricType)
	}
	if enriched.Value != raw.Value {
		t.Errorf("expected value %f, got %f", raw.Value, enriched.Value)
	}
	if enriched.ProcessorID != processorID {
		t.Errorf("expected processor_id %s, got %s", processorID, enriched.ProcessorID)
	}
	if enriched.ProcessedAt == "" {
		t.Error("expected processed_at to be set")
	}
}
