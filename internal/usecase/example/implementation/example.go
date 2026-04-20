package implementation

import (
	"context"
	"fmt"
	"net/http"

	"github.com/miqdadyyy/gorago/internal/constant"
	"github.com/miqdadyyy/gorago/internal/pkg/errors"
	"github.com/miqdadyyy/gorago/internal/pkg/log"
	"github.com/miqdadyyy/gorago/internal/pkg/pubsub"
	examplerp "github.com/miqdadyyy/gorago/internal/repository/example"
	exampleuc "github.com/miqdadyyy/gorago/internal/usecase/example"
)

type ExampleUsecase struct {
	exampleRepository examplerp.ExampleRepositoryInterface
	pubsubClient      pubsub.IPubSub
}

func (e *ExampleUsecase) TestHttpSuccess(
	ctx context.Context,
) (data interface{}, err errors.IError) {
	logger := log.WithContext(ctx)
	logger.Info("ini info")
	logger.Error("error bang")
	return map[string]string{
		"a": "b",
		"c": "d",
	}, nil
}

func (e *ExampleUsecase) TestHttpBadRequest(
	ctx context.Context,
) (err errors.IError) {
	return errors.New(http.StatusBadRequest, fmt.Errorf("some error"))
}

func (e *ExampleUsecase) TestExample(ctx context.Context) {
	logger := log.WithContext(ctx)
	err := e.pubsubClient.Publish(ctx, constant.PubSubTopicTest, map[string]string{
		"Bapak": "Kau",
	})
	if err != nil {
		logger.Error("Failed to publish to Worker")
	}
}

func NewExampleUsecase(
	exampleRepository examplerp.ExampleRepositoryInterface,
	pubsubClient pubsub.IPubSub,
) exampleuc.IExampleUsecase {
	return &ExampleUsecase{
		exampleRepository: exampleRepository,
		pubsubClient:      pubsubClient,
	}
}
