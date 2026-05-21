package usecase

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"github.com/arturito143/teste_vaga/services/aggregator/internal/domain"
)

type mockEventRepo struct {
	events map[string]*domain.ProcessedEvent
}

func newMockEventRepo() *mockEventRepo {
	return &mockEventRepo{events: make(map[string]*domain.ProcessedEvent)}
}

func (m *mockEventRepo) GetByDeveloper(_ context.Context, developerID string) ([]domain.ProcessedEvent, error) {
	var result []domain.ProcessedEvent
	for _, e := range m.events {
		if e.DeveloperID == developerID {
			result = append(result, *e)
		}
	}
	return result, nil
}

type mockSummaryRepo struct {
	summaries map[string]*domain.DeveloperSummary
}

func newMockSummaryRepo() *mockSummaryRepo {
	return &mockSummaryRepo{summaries: make(map[string]*domain.DeveloperSummary)}
}

func (m *mockSummaryRepo) Get(_ context.Context, developerID string) (*domain.DeveloperSummary, error) {
	s, ok := m.summaries[developerID]
	if !ok {
		return nil, nil
	}
	return s, nil
}

type mockTxRepo struct {
	events    map[string]*domain.ProcessedEvent
	summaries map[string]*domain.DeveloperSummary
}

func newMockTxRepo(summaries map[string]*domain.DeveloperSummary) *mockTxRepo {
	return &mockTxRepo{
		events:    make(map[string]*domain.ProcessedEvent),
		summaries: summaries,
	}
}

func (m *mockTxRepo) SaveEventAndUpdateSummary(_ context.Context, event *domain.ProcessedEvent) error {
	if _, exists := m.events[event.EventID]; exists {
		return domain.ErrDuplicateEvent
	}
	m.events[event.EventID] = event

	s, ok := m.summaries[event.DeveloperID]
	if !ok {
		s = &domain.DeveloperSummary{DeveloperID: event.DeveloperID}
		m.summaries[event.DeveloperID] = s
	}

	s.EventsProcessed++
	s.LastActivity = event.Timestamp

	switch domain.MetricType(event.MetricType) {
	case domain.MetricCommits:
		s.TotalCommits += int64(event.Value)
	case domain.MetricPullRequests:
		s.TotalPullRequests += int64(event.Value)
	case domain.MetricReviewTimeMinutes:
		s.TotalReviewTimeMinutes += event.Value
		s.ReviewTimeCount++
	}

	return nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestAggregator_ProcessNewEvent(t *testing.T) {
	summaries := make(map[string]*domain.DeveloperSummary)
	eventRepo := newMockEventRepo()
	summaryRepo := &mockSummaryRepo{summaries: summaries}
	txRepo := newMockTxRepo(summaries)
	agg := NewAggregator(eventRepo, summaryRepo, txRepo, testLogger())

	event := &domain.ProcessedEvent{
		EventID:     "event-1",
		DeveloperID: "dev-001",
		MetricType:  "commits",
		Value:       5,
		Timestamp:   "2025-04-01T10:00:00Z",
	}

	err := agg.Process(context.Background(), event)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(txRepo.events) != 1 {
		t.Errorf("expected 1 event saved, got %d", len(txRepo.events))
	}

	summary := summaries["dev-001"]
	if summary == nil {
		t.Fatal("expected summary to exist")
	}
	if summary.TotalCommits != 5 {
		t.Errorf("expected total_commits 5, got %d", summary.TotalCommits)
	}
	if summary.EventsProcessed != 1 {
		t.Errorf("expected events_processed 1, got %d", summary.EventsProcessed)
	}
}

func TestAggregator_DuplicateEvent(t *testing.T) {
	summaries := make(map[string]*domain.DeveloperSummary)
	eventRepo := newMockEventRepo()
	summaryRepo := &mockSummaryRepo{summaries: summaries}
	txRepo := newMockTxRepo(summaries)
	agg := NewAggregator(eventRepo, summaryRepo, txRepo, testLogger())

	event := &domain.ProcessedEvent{
		EventID:     "event-1",
		DeveloperID: "dev-001",
		MetricType:  "commits",
		Value:       5,
		Timestamp:   "2025-04-01T10:00:00Z",
	}

	if err := agg.Process(context.Background(), event); err != nil {
		t.Fatalf("first process: %v", err)
	}

	if err := agg.Process(context.Background(), event); err != nil {
		t.Fatalf("duplicate process should not error, got %v", err)
	}

	summary := summaries["dev-001"]
	if summary.TotalCommits != 5 {
		t.Errorf("expected total_commits 5 (not doubled), got %d", summary.TotalCommits)
	}
	if summary.EventsProcessed != 1 {
		t.Errorf("expected events_processed 1 (not doubled), got %d", summary.EventsProcessed)
	}
}

func TestAggregator_MultipleMetricTypes(t *testing.T) {
	summaries := make(map[string]*domain.DeveloperSummary)
	eventRepo := newMockEventRepo()
	summaryRepo := &mockSummaryRepo{summaries: summaries}
	txRepo := newMockTxRepo(summaries)
	agg := NewAggregator(eventRepo, summaryRepo, txRepo, testLogger())

	events := []*domain.ProcessedEvent{
		{EventID: "e1", DeveloperID: "dev-001", MetricType: "commits", Value: 10, Timestamp: "2025-04-01T10:00:00Z"},
		{EventID: "e2", DeveloperID: "dev-001", MetricType: "pull_requests", Value: 3, Timestamp: "2025-04-02T10:00:00Z"},
		{EventID: "e3", DeveloperID: "dev-001", MetricType: "review_time_minutes", Value: 45, Timestamp: "2025-04-03T10:00:00Z"},
		{EventID: "e4", DeveloperID: "dev-001", MetricType: "review_time_minutes", Value: 60, Timestamp: "2025-04-04T10:00:00Z"},
	}

	for _, e := range events {
		if err := agg.Process(context.Background(), e); err != nil {
			t.Fatalf("process event %s: %v", e.EventID, err)
		}
	}

	summary, err := agg.GetSummary(context.Background(), "dev-001")
	if err != nil {
		t.Fatalf("get summary: %v", err)
	}

	if summary.TotalCommits != 10 {
		t.Errorf("expected total_commits 10, got %d", summary.TotalCommits)
	}
	if summary.TotalPullRequests != 3 {
		t.Errorf("expected total_pull_requests 3, got %d", summary.TotalPullRequests)
	}
	if summary.AvgReviewTimeMinutes != 52.5 {
		t.Errorf("expected avg_review_time 52.5, got %f", summary.AvgReviewTimeMinutes)
	}
	if summary.EventsProcessed != 4 {
		t.Errorf("expected events_processed 4, got %d", summary.EventsProcessed)
	}
}

func TestAggregator_GetEvents(t *testing.T) {
	summaries := make(map[string]*domain.DeveloperSummary)
	eventRepo := newMockEventRepo()
	summaryRepo := &mockSummaryRepo{summaries: summaries}
	txRepo := newMockTxRepo(summaries)
	agg := NewAggregator(eventRepo, summaryRepo, txRepo, testLogger())

	// Add events to eventRepo for GetEvents queries
	eventRepo.events["e1"] = &domain.ProcessedEvent{EventID: "e1", DeveloperID: "dev-001", MetricType: "commits", Value: 5, Timestamp: "2025-04-01T10:00:00Z"}
	eventRepo.events["e2"] = &domain.ProcessedEvent{EventID: "e2", DeveloperID: "dev-002", MetricType: "commits", Value: 3, Timestamp: "2025-04-01T10:00:00Z"}

	dev1Events, err := agg.GetEvents(context.Background(), "dev-001")
	if err != nil {
		t.Fatalf("get events: %v", err)
	}
	if len(dev1Events) != 1 {
		t.Errorf("expected 1 event for dev-001, got %d", len(dev1Events))
	}
}
