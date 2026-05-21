package usecase

import (
	"context"
	"errors"
	"log/slog"

	"github.com/arturito143/teste_vaga/services/aggregator/internal/domain"
)

type EventRepository interface {
	Save(ctx context.Context, event *domain.ProcessedEvent) error
	GetByDeveloper(ctx context.Context, developerID string) ([]domain.ProcessedEvent, error)
}

type SummaryRepository interface {
	Update(ctx context.Context, event *domain.ProcessedEvent) error
	Get(ctx context.Context, developerID string) (*domain.DeveloperSummary, error)
}

type Aggregator struct {
	eventRepo   EventRepository
	summaryRepo SummaryRepository
	logger      *slog.Logger
}

func NewAggregator(eventRepo EventRepository, summaryRepo SummaryRepository, logger *slog.Logger) *Aggregator {
	return &Aggregator{
		eventRepo:   eventRepo,
		summaryRepo: summaryRepo,
		logger:      logger,
	}
}

func (a *Aggregator) Process(ctx context.Context, event *domain.ProcessedEvent) error {
	logger := a.logger.With("event_id", event.EventID, "developer_id", event.DeveloperID)

	err := a.eventRepo.Save(ctx, event)
	if err != nil {
		if errors.Is(err, domain.ErrDuplicateEvent) {
			logger.Info("duplicate event, skipping")
			return nil
		}
		logger.Error("failed to save event", "error", err)
		return err
	}

	if err := a.summaryRepo.Update(ctx, event); err != nil {
		logger.Error("failed to update summary", "error", err)
		return err
	}

	logger.Info("event aggregated successfully", "metric_type", event.MetricType)
	return nil
}

func (a *Aggregator) GetEvents(ctx context.Context, developerID string) ([]domain.ProcessedEvent, error) {
	return a.eventRepo.GetByDeveloper(ctx, developerID)
}

func (a *Aggregator) GetSummary(ctx context.Context, developerID string) (*domain.DeveloperSummary, error) {
	summary, err := a.summaryRepo.Get(ctx, developerID)
	if err != nil {
		return nil, err
	}
	if summary != nil {
		summary.ComputeAvgReviewTime()
	}
	return summary, nil
}
