package cli

import (
	"github.com/Aincrads/go-project-template/internal/pkg/log"
	"github.com/Aincrads/go-project-template/internal/usecase/example"
	"github.com/Aincrads/go-project-template/internal/usecase/migration"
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
