//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"

	clihandler "github.com/miqdadyyy/gorago/internal/handler/cli"
	"github.com/miqdadyyy/gorago/internal/pkg/provider"
	examplerpi "github.com/miqdadyyy/gorago/internal/repository/example/implementation"
	exampleuci "github.com/miqdadyyy/gorago/internal/usecase/example/implementation"
	migrationuci "github.com/miqdadyyy/gorago/internal/usecase/migration/implementation"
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
