package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	dbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/arturito143/teste_vaga/services/aggregator/internal/domain"
)

type EventRepository struct {
	client     *dynamodb.Client
	tableName  string
	indexName  string
	logger     *slog.Logger
}

func NewEventRepository(client *dynamodb.Client, tableName string, logger *slog.Logger) *EventRepository {
	return &EventRepository{
		client:    client,
		tableName: tableName,
		indexName: "developer_id-index",
		logger:    logger,
	}
}

func (r *EventRepository) Save(ctx context.Context, event *domain.ProcessedEvent) error {
	item, err := attributevalue.MarshalMap(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(event_id)"),
	})
	if err != nil {
		var condErr *dbtypes.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			return domain.ErrDuplicateEvent
		}
		return fmt.Errorf("put item: %w", err)
	}

	return nil
}

func (r *EventRepository) GetByDeveloper(ctx context.Context, developerID string) ([]domain.ProcessedEvent, error) {
	output, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String(r.indexName),
		KeyConditionExpression: aws.String("developer_id = :dev_id"),
		ExpressionAttributeValues: map[string]dbtypes.AttributeValue{
			":dev_id": &dbtypes.AttributeValueMemberS{Value: developerID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("query events: %w", err)
	}

	var events []domain.ProcessedEvent
	if err := attributevalue.UnmarshalListOfMaps(output.Items, &events); err != nil {
		return nil, fmt.Errorf("unmarshal events: %w", err)
	}

	return events, nil
}

type SummaryRepository struct {
	client    *dynamodb.Client
	tableName string
	logger    *slog.Logger
}

func NewSummaryRepository(client *dynamodb.Client, tableName string, logger *slog.Logger) *SummaryRepository {
	return &SummaryRepository{
		client:    client,
		tableName: tableName,
		logger:    logger,
	}
}

func (r *SummaryRepository) Update(ctx context.Context, event *domain.ProcessedEvent) error {
	key := map[string]dbtypes.AttributeValue{
		"developer_id": &dbtypes.AttributeValueMemberS{Value: event.DeveloperID},
	}

	updateExpr := "ADD events_processed :one"
	exprValues := map[string]dbtypes.AttributeValue{
		":one": &dbtypes.AttributeValueMemberN{Value: "1"},
		":ts":  &dbtypes.AttributeValueMemberS{Value: event.Timestamp},
	}

	switch domain.MetricType(event.MetricType) {
	case domain.MetricCommits:
		updateExpr += ", total_commits :val"
		exprValues[":val"] = &dbtypes.AttributeValueMemberN{Value: fmt.Sprintf("%g", event.Value)}
	case domain.MetricPullRequests:
		updateExpr += ", total_pull_requests :val"
		exprValues[":val"] = &dbtypes.AttributeValueMemberN{Value: fmt.Sprintf("%g", event.Value)}
	case domain.MetricReviewTimeMinutes:
		updateExpr += ", total_review_time_minutes :val, review_time_count :one"
		exprValues[":val"] = &dbtypes.AttributeValueMemberN{Value: fmt.Sprintf("%g", event.Value)}
	}

	updateExpr += " SET last_activity = :ts"

	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 aws.String(r.tableName),
		Key:                      key,
		UpdateExpression:          aws.String(updateExpr),
		ExpressionAttributeValues: exprValues,
	})
	if err != nil {
		return fmt.Errorf("update summary: %w", err)
	}

	return nil
}

type TransactionalRepository struct {
	client       *dynamodb.Client
	eventsTable  string
	summaryTable string
	logger       *slog.Logger
}

func NewTransactionalRepository(client *dynamodb.Client, eventsTable, summaryTable string, logger *slog.Logger) *TransactionalRepository {
	return &TransactionalRepository{
		client:       client,
		eventsTable:  eventsTable,
		summaryTable: summaryTable,
		logger:       logger,
	}
}

func (r *TransactionalRepository) SaveEventAndUpdateSummary(ctx context.Context, event *domain.ProcessedEvent) error {
	item, err := attributevalue.MarshalMap(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	updateExpr := "ADD events_processed :one"
	exprValues := map[string]dbtypes.AttributeValue{
		":one": &dbtypes.AttributeValueMemberN{Value: "1"},
		":ts":  &dbtypes.AttributeValueMemberS{Value: event.Timestamp},
	}

	switch domain.MetricType(event.MetricType) {
	case domain.MetricCommits:
		updateExpr += ", total_commits :val"
		exprValues[":val"] = &dbtypes.AttributeValueMemberN{Value: fmt.Sprintf("%g", event.Value)}
	case domain.MetricPullRequests:
		updateExpr += ", total_pull_requests :val"
		exprValues[":val"] = &dbtypes.AttributeValueMemberN{Value: fmt.Sprintf("%g", event.Value)}
	case domain.MetricReviewTimeMinutes:
		updateExpr += ", total_review_time_minutes :val, review_time_count :one"
		exprValues[":val"] = &dbtypes.AttributeValueMemberN{Value: fmt.Sprintf("%g", event.Value)}
	}

	updateExpr += " SET last_activity = :ts"

	_, err = r.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: []dbtypes.TransactWriteItem{
			{
				Put: &dbtypes.Put{
					TableName:           aws.String(r.eventsTable),
					Item:                item,
					ConditionExpression: aws.String("attribute_not_exists(event_id)"),
				},
			},
			{
				Update: &dbtypes.Update{
					TableName: aws.String(r.summaryTable),
					Key: map[string]dbtypes.AttributeValue{
						"developer_id": &dbtypes.AttributeValueMemberS{Value: event.DeveloperID},
					},
					UpdateExpression:          aws.String(updateExpr),
					ExpressionAttributeValues: exprValues,
				},
			},
		},
	})
	if err != nil {
		var txErr *dbtypes.TransactionCanceledException
		if errors.As(err, &txErr) {
			for _, reason := range txErr.CancellationReasons {
				if reason.Code != nil && *reason.Code == "ConditionalCheckFailed" {
					return domain.ErrDuplicateEvent
				}
			}
		}
		return fmt.Errorf("transact write: %w", err)
	}

	return nil
}

func (r *SummaryRepository) Get(ctx context.Context, developerID string) (*domain.DeveloperSummary, error) {
	output, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]dbtypes.AttributeValue{
			"developer_id": &dbtypes.AttributeValueMemberS{Value: developerID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("get summary: %w", err)
	}

	if output.Item == nil {
		return nil, nil
	}

	var summary domain.DeveloperSummary
	if err := attributevalue.UnmarshalMap(output.Item, &summary); err != nil {
		return nil, fmt.Errorf("unmarshal summary: %w", err)
	}

	return &summary, nil
}
