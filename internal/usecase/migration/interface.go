package migration

import (
	"context"
)

type IMigrationUsecase interface {
	UpMigration(ctx context.Context) (err error)
	DownMigration(ctx context.Context) (err error)
	FixDirtyMigration(ctx context.Context) (err error)
}
