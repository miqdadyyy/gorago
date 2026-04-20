package worker

import (
	"github.com/miqdadyyy/gorago/internal/pkg/log"
	ingestionuc "github.com/miqdadyyy/gorago/internal/usecase/ingestion"
)

type Handler struct {
	logger           *log.Logger
	ingestionUsecase ingestionuc.IIngestionUsecase
}

func NewHandler(
	logger *log.Logger,
	ingestionUsecase ingestionuc.IIngestionUsecase,
) *Handler {
	return &Handler{
		logger:           logger,
		ingestionUsecase: ingestionUsecase,
	}
}
