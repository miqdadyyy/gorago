package cli

import (
	"github.com/urfave/cli/v2"
)

func (h *Handler) HandleUpMigration(ctx *cli.Context) error {
	return h.migrationUsecase.UpMigration(ctx.Context)
}

func (h *Handler) HandleDownMigration(ctx *cli.Context) error {
	return h.migrationUsecase.DownMigration(ctx.Context)
}

func (h *Handler) HandleFixDirtyMigration(ctx *cli.Context) error {
	return h.migrationUsecase.FixDirtyMigration(ctx.Context)
}

func (h *Handler) HandleRefreshMigration(ctx *cli.Context) error {
	if err := h.migrationUsecase.DownMigration(ctx.Context); err != nil {
		return err
	}

	if err := h.migrationUsecase.UpMigration(ctx.Context); err != nil {
		return err
	}

	return nil
}
