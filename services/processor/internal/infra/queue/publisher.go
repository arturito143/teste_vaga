package queue

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/arturito143/teste_vaga/services/processor/internal/domain"
)

const (
	maxRetries    = 3
	baseBackoffMs = 100
)

type Publisher struct {
	client   *sqs.Client
	queueURL string
	logger   *slog.Logger
}

func NewPublisher(client *sqs.Client, queueURL string, logger *slog.Logger) *Publisher {
	return &Publisher{
		client:   client,
		queueURL: queueURL,
		logger:   logger,
	}
}

func (p *Publisher) Publish(ctx context.Context, event *domain.ProcessedEvent) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return p.withRetry(ctx, func() error {
		_, err := p.client.SendMessage(ctx, &sqs.SendMessageInput{
			QueueUrl:    aws.String(p.queueURL),
			MessageBody: aws.String(string(body)),
		})
		return err
	})
}

func (p *Publisher) withRetry(ctx context.Context, fn func() error) error {
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		lastErr = fn()
		if lastErr == nil {
			return nil
		}

		p.logger.Warn("publish attempt failed, retrying",
			"attempt", attempt+1,
			"error", lastErr,
		)

		if attempt < maxRetries {
			backoff := time.Duration(math.Pow(2, float64(attempt))) * baseBackoffMs * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}
	}
	return lastErr
}
