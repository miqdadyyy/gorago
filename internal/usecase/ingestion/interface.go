package ingestion

import (
	"context"
	"github.com/miqdadyyy/gorago/internal/entity"
	"github.com/miqdadyyy/gorago/internal/pkg/errors"
)

type IIngestionUsecase interface {
	ProcessDocumentIngestion(
		ctx context.Context,
		request entity.ProcessDocumentIngestionRequest,
	) (response entity.ProcessDocumentIngestionResponse, errs errors.IError)
	ProcessDocumentPageIngestion(
		ctx context.Context,
		request entity.ProcessDocumentPageIngestionRequest,
	) (response entity.ProcessDocumentPageIngestionResponse, errs errors.IError)
	GenerateChunkEmbeddings(
		ctx context.Context,
		request entity.GenerateChunkEmbeddingsRequest,
	) (response entity.GenerateChunkEmbeddingsResponse, errs errors.IError)
}
