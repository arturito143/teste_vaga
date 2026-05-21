package usecase

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"

	"github.com/arturito143/teste_vaga/services/processor/internal/domain"
)

type mockPublisher struct {
	published []*domain.ProcessedEvent
	err       error
}

func (m *mockPublisher) Publish(_ context.Context, event *domain.ProcessedEvent) error {
	if m.err != nil {
		return m.err
	}
	m.published = append(m.published, event)
	return nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestProcessor_ValidEvent(t *testing.T) {
	pub := &mockPublisher{}
	proc := NewProcessor(pub, "test-processor", testLogger())

	raw := &domain.RawEvent{
		EventID:     "550e8400-e29b-41d4-a716-446655440001",
		DeveloperID: "dev-001",
		MetricType:  "commits",
		Value:       5,
		Repository:  "org/repo",
		Timestamp:   "2025-04-01T10:00:00Z",
	}

	err := proc.Process(context.Background(), raw)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(pub.published) != 1 {
		t.Fatalf("expected 1 published event, got %d", len(pub.published))
	}

	pe := pub.published[0]
	if pe.EventID != raw.EventID {
		t.Errorf("expected event_id %s, got %s", raw.EventID, pe.EventID)
	}
	if pe.ProcessorID != "test-processor" {
		t.Errorf("expected processor_id 'test-processor', got %s", pe.ProcessorID)
	}
	if pe.ProcessedAt == "" {
		t.Error("expected processed_at to be set")
	}
}

func TestProcessor_InvalidEvent(t *testing.T) {
	pub := &mockPublisher{}
	proc := NewProcessor(pub, "test-processor", testLogger())

	raw := &domain.RawEvent{
		EventID:     "",
		DeveloperID: "dev-001",
		MetricType:  "commits",
		Value:       5,
		Repository:  "org/repo",
		Timestamp:   "2025-04-01T10:00:00Z",
	}

	err := proc.Process(context.Background(), raw)
	if err == nil {
		t.Fatal("expected validation error")
	}

	var vErr *domain.ValidationError
	if !errors.As(err, &vErr) {
		t.Fatalf("expected ValidationError, got %T", err)
	}

	if len(pub.published) != 0 {
		t.Error("expected no events published for invalid event")
	}
}

func TestProcessor_PublishError(t *testing.T) {
	pub := &mockPublisher{err: errors.New("sqs error")}
	proc := NewProcessor(pub, "test-processor", testLogger())

	raw := &domain.RawEvent{
		EventID:     "550e8400-e29b-41d4-a716-446655440001",
		DeveloperID: "dev-001",
		MetricType:  "commits",
		Value:       5,
		Repository:  "org/repo",
		Timestamp:   "2025-04-01T10:00:00Z",
	}

	err := proc.Process(context.Background(), raw)
	if err == nil {
		t.Fatal("expected publish error")
	}
}
