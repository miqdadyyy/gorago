package implementation

import (
	"context"

	"github.com/golang-migrate/migrate/v4"

	"github.com/Aincrads/go-project-template/internal/pkg/log"

	"gorm.io/gorm"

	"github.com/Aincrads/go-project-template/internal/usecase/migration"
)

type MigrationUsecase struct {
	db                *gorm.DB
	migrationInstance *migrate.Migrate
}

func (u *MigrationUsecase) UpMigration(ctx context.Context) (err error) {
	logger := log.WithContext(ctx)
	if err := u.migrationInstance.Up(); err != nil {
		logger.Errorf("failed migration up: %v", err)
		return err
	}

	logger.Info("successfully up migration")

	return nil
}

func (u *MigrationUsecase) DownMigration(ctx context.Context) (err error) {
	logger := log.WithContext(ctx)
	if err := u.migrationInstance.Down(); err != nil {
		logger.Errorf("failed migration up: %v", err)
		return err
	}

	logger.Info("successfully down migration")

	return nil
}

func (u *MigrationUsecase) FixDirtyMigration(ctx context.Context) (err error) {
	logger := log.WithContext(ctx)
	version, isDirty, err := u.migrationInstance.Version()
	if err != nil {
		logger.Errorf("failed get migration version: %v", err)
		return err
	}

	if isDirty {
		if err = u.migrationInstance.Force(int(version)); err != nil {
			logger.Errorf("failed force migration: %v", err)
			return err
		}
	}

	logger.Info("successfully force migration")

	return nil
}

func NewMigrationUsecase(
	db *gorm.DB,
	migrationInstance *migrate.Migrate,
) migration.IMigrationUsecase {
	return &MigrationUsecase{
		db:                db,
		migrationInstance: migrationInstance,
	}
}
