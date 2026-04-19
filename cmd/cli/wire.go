//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"

	clihandler "github.com/Aincrads/go-project-template/internal/handler/cli"
	"github.com/Aincrads/go-project-template/internal/pkg/provider"
	examplerpi "github.com/Aincrads/go-project-template/internal/repository/example/implementation"
	exampleuci "github.com/Aincrads/go-project-template/internal/usecase/example/implementation"
	migrationuci "github.com/Aincrads/go-project-template/internal/usecase/migration/implementation"
)

var (
	PkgSet = wire.NewSet(
		provider.ProvideConfig,
		provider.ProvideDatabase,
		provider.ProvideMigrationInstance,
		provider.ProvidePubSub,
		provider.ProvideCLILogger,
	)

	RepoSet = wire.NewSet(
		examplerpi.NewExampleRepository,
	)

	UsecaseSet = wire.NewSet(
		exampleuci.NewExampleUsecase,
		migrationuci.NewMigrationUsecase,
	)

	AllSet = wire.NewSet(
		PkgSet,
		RepoSet,
		UsecaseSet,
		clihandler.NewHandler,
	)
)

func InitHandler() *clihandler.Handler {
	wire.Build(AllSet)
	return nil
}
