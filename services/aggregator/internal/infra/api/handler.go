package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/arturito143/teste_vaga/services/aggregator/internal/domain"
	"github.com/arturito143/teste_vaga/services/aggregator/internal/usecase"
)

type Handler struct {
	aggregator *usecase.Aggregator
	sqsClient  *sqs.Client
	dbClient   *dynamodb.Client
	logger     *slog.Logger
}

func NewHandler(aggregator *usecase.Aggregator, sqsClient *sqs.Client, dbClient *dynamodb.Client, logger *slog.Logger) *Handler {
	return &Handler{
		aggregator: aggregator,
		sqsClient:  sqsClient,
		dbClient:   dbClient,
		logger:     logger,
	}
}

func (h *Handler) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /metrics/{developer_id}/summary", h.handleGetSummary)
	mux.HandleFunc("GET /metrics/{developer_id}", h.handleGetEvents)
	mux.HandleFunc("GET /health", h.handleHealth)
	return mux
}

func (h *Handler) handleGetEvents(w http.ResponseWriter, r *http.Request) {
	developerID := r.PathValue("developer_id")
	if developerID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "developer_id is required"})
		return
	}

	events, err := h.aggregator.GetEvents(r.Context(), developerID)
	if err != nil {
		h.logger.Error("failed to get events", "developer_id", developerID, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	if events == nil {
		events = []domain.ProcessedEvent{}
	}

	writeJSON(w, http.StatusOK, events)
}

func (h *Handler) handleGetSummary(w http.ResponseWriter, r *http.Request) {
	developerID := r.PathValue("developer_id")
	if developerID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "developer_id is required"})
		return
	}

	summary, err := h.aggregator.GetSummary(r.Context(), developerID)
	if err != nil {
		h.logger.Error("failed to get summary", "developer_id", developerID, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	if summary == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "developer not found"})
		return
	}

	writeJSON(w, http.StatusOK, summary)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sqsOK := true
	if _, err := h.sqsClient.ListQueues(ctx, &sqs.ListQueuesInput{}); err != nil {
		sqsOK = false
	}

	dbOK := true
	if _, err := h.dbClient.ListTables(ctx, &dynamodb.ListTablesInput{}); err != nil {
		dbOK = false
	}

	status := "healthy"
	httpStatus := http.StatusOK
	if !sqsOK || !dbOK {
		status = "unhealthy"
		httpStatus = http.StatusServiceUnavailable
	}

	writeJSON(w, httpStatus, map[string]interface{}{
		"status":   status,
		"sqs":      sqsOK,
		"dynamodb": dbOK,
	})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
