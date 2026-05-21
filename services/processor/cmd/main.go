package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/arturito143/teste_vaga/services/processor/internal/domain"
	"github.com/arturito143/teste_vaga/services/processor/internal/infra/config"
	"github.com/arturito143/teste_vaga/services/processor/internal/infra/queue"
	"github.com/arturito143/teste_vaga/services/processor/internal/infra/worker"
	"github.com/arturito143/teste_vaga/services/processor/internal/usecase"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg := config.Load()
	logger.Info("starting processor",
		"worker_count", cfg.WorkerCount,
		"processor_id", cfg.ProcessorID,
	)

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

	rawQueueURL, err := resolveQueueURL(ctx, sqsClient, cfg.RawEventsQueue)
	if err != nil {
		logger.Error("failed to resolve raw-events queue URL", "error", err)
		os.Exit(1)
	}

	processedQueueURL, err := resolveQueueURL(ctx, sqsClient, cfg.ProcessedEventsQueue)
	if err != nil {
		logger.Error("failed to resolve processed-events queue URL", "error", err)
		os.Exit(1)
	}

	consumer := queue.NewConsumer(sqsClient, rawQueueURL, logger)
	publisher := queue.NewPublisher(sqsClient, processedQueueURL, logger)
	proc := usecase.NewProcessor(publisher, cfg.ProcessorID, logger)

	pool := worker.NewPool(cfg.WorkerCount)
	pool.Start()

	consumerCtx, consumerCancel := context.WithCancel(ctx)
	consumerDone := make(chan struct{})

	go func() {
		defer close(consumerDone)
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
				msg := msg
				pool.Submit(func() {
					eventLogger := logger.With("message_id", *msg.MessageId)

					var raw domain.RawEvent
					if err := json.Unmarshal([]byte(*msg.Body), &raw); err != nil {
						eventLogger.Error("failed to unmarshal message", "error", err)
						return
					}

					eventLogger = eventLogger.With("event_id", raw.EventID)

					if err := proc.Process(context.Background(), &raw); err != nil {
						eventLogger.Warn("failed to process event", "error", err)
						return
					}

					if err := consumer.Delete(context.Background(), *msg.ReceiptHandle); err != nil {
						eventLogger.Error("failed to delete message", "error", err)
					}
				})
			}
		}
	}()

	logger.Info("processor started, waiting for messages...")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	logger.Info("received shutdown signal, stopping consumer...")
	consumerCancel()
	<-consumerDone

	logger.Info("draining worker pool...")
	pool.Stop()

	logger.Info("processor shutdown complete")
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
