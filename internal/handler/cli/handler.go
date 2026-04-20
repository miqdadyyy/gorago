package cli

import (
	"github.com/miqdadyyy/gorago/internal/pkg/log"
	"github.com/miqdadyyy/gorago/internal/usecase/example"
	"github.com/miqdadyyy/gorago/internal/usecase/migration"
)

type Handler struct {
	logger           *log.Logger
	exampleUsecase   example.IExampleUsecase
	migrationUsecase migration.IMigrationUsecase
}

func NewHandler(
	logger *log.Logger,
	exampleUsecase example.IExampleUsecase,
	migrationUsecase migration.IMigrationUsecase,
) *Handler {
	return &Handler{
		logger:           logger,
		exampleUsecase:   exampleUsecase,
		migrationUsecase: migrationUsecase,
	}
}
