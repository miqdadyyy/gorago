//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"

	grpchandler "github.com/Aincrads/go-project-template/internal/handler/grpc"
	"github.com/Aincrads/go-project-template/internal/pkg/provider"
	examplerpi "github.com/Aincrads/go-project-template/internal/repository/example/implementation"
	exampleuci "github.com/Aincrads/go-project-template/internal/usecase/example/implementation"
)

var (
	PkgSet = wire.NewSet(
		provider.ProvideConfig,
		provider.ProvidePubSub,
		provider.ProvideGrpcLogger,
	)

	RepoSet = wire.NewSet(
		examplerpi.NewExampleRepository,
	)

	UsecaseSet = wire.NewSet(
		exampleuci.NewExampleUsecase,
	)

	AllSet = wire.NewSet(
		PkgSet,
		RepoSet,
		UsecaseSet,
		grpchandler.NewHandler,
	)
)

func InitHandler() *grpchandler.Handler {
	wire.Build(AllSet)
	return nil
}
