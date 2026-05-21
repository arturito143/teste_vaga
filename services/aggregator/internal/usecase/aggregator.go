package usecase

import (
	"context"
	"errors"
	"log/slog"

	"github.com/arturito143/teste_vaga/services/aggregator/internal/domain"
)

type EventRepository interface {
	GetByDeveloper(ctx context.Context, developerID string) ([]domain.ProcessedEvent, error)
}

type SummaryRepository interface {
	Get(ctx context.Context, developerID string) (*domain.DeveloperSummary, error)
}

type TransactionalRepository interface {
	SaveEventAndUpdateSummary(ctx context.Context, event *domain.ProcessedEvent) error
}

type Aggregator struct {
	eventRepo   EventRepository
	summaryRepo SummaryRepository
	txRepo      TransactionalRepository
	logger      *slog.Logger
}

func NewAggregator(eventRepo EventRepository, summaryRepo SummaryRepository, txRepo TransactionalRepository, logger *slog.Logger) *Aggregator {
	return &Aggregator{
		eventRepo:   eventRepo,
		summaryRepo: summaryRepo,
		txRepo:      txRepo,
		logger:      logger,
	}
}

func (a *Aggregator) Process(ctx context.Context, event *domain.ProcessedEvent) error {
	logger := a.logger.With("event_id", event.EventID, "developer_id", event.DeveloperID)

	err := a.txRepo.SaveEventAndUpdateSummary(ctx, event)
	if err != nil {
		if errors.Is(err, domain.ErrDuplicateEvent) {
			logger.Info("duplicate event, skipping")
			return nil
		}
		logger.Error("failed to save event and update summary", "error", err)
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
