package usecase

import (
	"context"
	"log/slog"

	"github.com/arturito143/teste_vaga/services/processor/internal/domain"
)

type EventPublisher interface {
	Publish(ctx context.Context, event *domain.ProcessedEvent) error
}

type Processor struct {
	publisher   EventPublisher
	processorID string
	logger      *slog.Logger
}

func NewProcessor(publisher EventPublisher, processorID string, logger *slog.Logger) *Processor {
	return &Processor{
		publisher:   publisher,
		processorID: processorID,
		logger:      logger,
	}
}

func (p *Processor) Process(ctx context.Context, raw *domain.RawEvent) error {
	logger := p.logger.With("event_id", raw.EventID)

	if err := domain.Validate(raw); err != nil {
		logger.Warn("event validation failed", "error", err)
		return err
	}

	enriched := domain.Enrich(raw, p.processorID)

	if err := p.publisher.Publish(ctx, enriched); err != nil {
		logger.Error("failed to publish processed event", "error", err)
		return err
	}

	logger.Info("event processed successfully",
		"developer_id", raw.DeveloperID,
		"metric_type", raw.MetricType,
	)
	return nil
}
