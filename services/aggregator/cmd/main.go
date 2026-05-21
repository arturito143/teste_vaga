package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/arturito143/teste_vaga/services/aggregator/internal/domain"
	"github.com/arturito143/teste_vaga/services/aggregator/internal/infra/api"
	"github.com/arturito143/teste_vaga/services/aggregator/internal/infra/config"
	"github.com/arturito143/teste_vaga/services/aggregator/internal/infra/queue"
	"github.com/arturito143/teste_vaga/services/aggregator/internal/infra/repository"
	"github.com/arturito143/teste_vaga/services/aggregator/internal/usecase"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg := config.Load()
	logger.Info("starting aggregator", "port", cfg.APIPort)

	ctx := context.Background()
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(cfg.AWSRegion),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider("test", "test", ""),
		),
	)
	if err != nil {
		logger.Error("failed to load AWS config", "error", err)
		os.Exit(1)
	}

	sqsClient := sqs.NewFromConfig(awsCfg, func(o *sqs.Options) {
		o.BaseEndpoint = &cfg.AWSEndpoint
	})
	dbClient := dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = &cfg.AWSEndpoint
	})

	queueURL, err := resolveQueueURL(ctx, sqsClient, cfg.ProcessedEventsQueue)
	if err != nil {
		logger.Error("failed to resolve processed-events queue URL", "error", err)
		os.Exit(1)
	}

	consumer := queue.NewConsumer(sqsClient, queueURL, logger)
	eventRepo := repository.NewEventRepository(dbClient, cfg.EventsTable, logger)
	summaryRepo := repository.NewSummaryRepository(dbClient, cfg.DeveloperSummaryTable, logger)
	txRepo := repository.NewTransactionalRepository(dbClient, cfg.EventsTable, cfg.DeveloperSummaryTable, logger)
	aggregator := usecase.NewAggregator(eventRepo, summaryRepo, txRepo, logger)

	handler := api.NewHandler(aggregator, sqsClient, dbClient, logger)
	srv := &http.Server{
		Addr:    ":" + cfg.APIPort,
		Handler: handler.Router(),
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server error", "error", err)
			os.Exit(1)
		}
	}()

	consumerCtx, consumerCancel := context.WithCancel(ctx)

	go func() {
		for {
			select {
			case <-consumerCtx.Done():
				return
			default:
			}

			msgs, err := consumer.Receive(consumerCtx)
			if err != nil {
				if consumerCtx.Err() != nil {
					return
				}
				logger.Error("failed to receive messages", "error", err)
				time.Sleep(time.Second)
				continue
			}

			for _, msg := range msgs {
				eventLogger := logger.With("message_id", *msg.MessageId)

				var event domain.ProcessedEvent
				if err := json.Unmarshal([]byte(*msg.Body), &event); err != nil {
					eventLogger.Error("failed to unmarshal message", "error", err)
					continue
				}

				eventLogger = eventLogger.With("event_id", event.EventID)

				if err := aggregator.Process(context.Background(), &event); err != nil {
					eventLogger.Error("failed to aggregate event", "error", err)
					continue
				}

				if err := consumer.Delete(context.Background(), *msg.ReceiptHandle); err != nil {
					eventLogger.Error("failed to delete message", "error", err)
				}
			}
		}
	}()

	logger.Info("aggregator started", "port", cfg.APIPort)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	logger.Info("received shutdown signal...")
	consumerCancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("http server shutdown error", "error", err)
	}

	logger.Info("aggregator shutdown complete")
}

func resolveQueueURL(ctx context.Context, client *sqs.Client, queueName string) (string, error) {
	for i := 0; i < 30; i++ {
		output, err := client.GetQueueUrl(ctx, &sqs.GetQueueUrlInput{
			QueueName: &queueName,
		})
		if err == nil {
			return *output.QueueUrl, nil
		}
		slog.Warn("queue not ready, retrying...", "queue", queueName, "attempt", i+1, "error", err)
		time.Sleep(2 * time.Second)
	}
	return "", fmt.Errorf("queue %s not available after retries", queueName)
}
