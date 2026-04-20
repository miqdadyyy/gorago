//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/miqdadyyy/gorago/internal/pkg/repository"

	spacerpi "github.com/miqdadyyy/gorago/internal/repository/space/implementation"
	ingestionuc "github.com/miqdadyyy/gorago/internal/usecase/ingestion/implementation"

	workerhandler "github.com/miqdadyyy/gorago/internal/handler/worker"
	"github.com/miqdadyyy/gorago/internal/pkg/provider"
	examplerpi "github.com/miqdadyyy/gorago/internal/repository/example/implementation"
	exampleuci "github.com/miqdadyyy/gorago/internal/usecase/example/implementation"
)

var (
	PkgSet = wire.NewSet(
		provider.ProvideConfig,
		provider.ProvidePubSub,
		provider.ProvideWorkerLogger,
		provider.ProvideDatabase,
		provider.ProvideCacheClient,
		provider.ProvideEncryptionProvider,
		provider.ProvideChunker,
		provider.ProvidePDF,
		repository.NewBaseRepository,
		provider.ProvideEmbedder,
		provider.ProvideStorage,
	)

	RepoSet = wire.NewSet(
		examplerpi.NewExampleRepository,
		spacerpi.NewSpaceRepository,
		spacerpi.NewSpaceDocumentRepository,
		spacerpi.NewSpaceDocumentIngestionRepository,
		spacerpi.NewSpaceDocumentChunk,
	)

	UsecaseSet = wire.NewSet(
		exampleuci.NewExampleUsecase,
		ingestionuc.NewIngestionUsecase,
	)

	AllSet = wire.NewSet(
		PkgSet,
		RepoSet,
		UsecaseSet,
		workerhandler.NewHandler,
	)
)

func InitHandler() *workerhandler.Handler {
	wire.Build(AllSet)
	return nil
}
