package worker

import (
	"context"
	"encoding/json"
	"github.com/miqdadyyy/gorago/internal/entity"
	"github.com/miqdadyyy/gorago/internal/pkg/pubsub"

	"github.com/miqdadyyy/gorago/internal/pkg/log"
)

func (h *Handler) HandleProcessDocumentIngestion(
	ctx context.Context,
	message *pubsub.Message,
) error {
	logger := log.WithContext(ctx)
	var request entity.ProcessDocumentIngestionRequest
	if err := json.Unmarshal(message.Body, &request); err != nil {
		logger.Errorf("failed to unmarshal message body: %v", err)
		return err
	}

	_, errs := h.ingestionUsecase.ProcessDocumentIngestion(ctx, request)
	if errs != nil {
		logger.Errorf("failed to process document ingestion: %v", errs)
		return errs
	}

	return errs
}

func (h *Handler) HandleProcessDocumentPageIngestion(
	ctx context.Context,
	message *pubsub.Message,
) error {
	logger := log.WithContext(ctx)
	var request entity.ProcessDocumentPageIngestionRequest
	if err := json.Unmarshal(message.Body, &request); err != nil {
		logger.Errorf("failed to unmarshal message body: %v", err)
		return err
	}

	_, errs := h.ingestionUsecase.ProcessDocumentPageIngestion(ctx, request)
	if errs != nil {
		logger.Errorf("failed to process document page ingestion: %v", errs)
		return errs
	}

	return errs
}

func (h *Handler) HandleGenerateChunkEmbeddings(
	ctx context.Context,
	message *pubsub.Message,
) error {
	logger := log.WithContext(ctx)
	var request entity.GenerateChunkEmbeddingsRequest
	if err := json.Unmarshal(message.Body, &request); err != nil {
		logger.Errorf("failed to unmarshal message body: %v", err)
		return err
	}

	_, errs := h.ingestionUsecase.GenerateChunkEmbeddings(ctx, request)
	if errs != nil {
		logger.Errorf("failed to process generate chunk embeddings: %v", errs)
		return errs
	}

	return errs
}
