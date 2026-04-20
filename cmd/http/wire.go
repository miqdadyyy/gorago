//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/miqdadyyy/gorago/internal/pkg/repository"
	spacerpi "github.com/miqdadyyy/gorago/internal/repository/space/implementation"
	spaceuc "github.com/miqdadyyy/gorago/internal/usecase/space/implementation"

	httphandler "github.com/miqdadyyy/gorago/internal/handler/http"
	httpmiddleware "github.com/miqdadyyy/gorago/internal/middleware/http"
	"github.com/miqdadyyy/gorago/internal/pkg/provider"
	examplerpi "github.com/miqdadyyy/gorago/internal/repository/example/implementation"
	exampleuci "github.com/miqdadyyy/gorago/internal/usecase/example/implementation"
)

var (
	PkgSet = wire.NewSet(
		provider.ProvideConfig,
		provider.ProvidePubSub,
		provider.ProvideHttpLogger,
		provider.ProvideDatabase,
		provider.ProvideCacheClient,
		provider.ProvideEncryptionProvider,
		repository.NewBaseRepository,
		provider.ProvideLLM,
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
		spaceuc.NewSpaceUsecase,
	)

	AllSet = wire.NewSet(
		PkgSet,
		RepoSet,
		UsecaseSet,
		httpmiddleware.NewHttpMiddleware,
		httphandler.NewHandler,
	)
)

func InitHandler() *httphandler.Handler {
	wire.Build(AllSet)
	return nil
}
