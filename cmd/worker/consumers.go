package main

import (
	"context"
	"github.com/miqdadyyy/gorago/internal/constant"
	"github.com/miqdadyyy/gorago/internal/pkg/pubsub"
)

func InitializeConsumers(app pubsub.IPubSub) {
	handler := InitHandler()
	_ = app.Subscribe(
		context.Background(),
		constant.PubSubTopicSpaceDocumentIngestion,
		handler.HandleProcessDocumentIngestion,
		pubsub.WithGroup(constant.PubSubChannelProcessIngestion),
	)

	_ = app.Subscribe(
		context.Background(),
		constant.PubSubTopicSpaceDocumentPageIngestion,
		handler.HandleProcessDocumentPageIngestion,
		pubsub.WithGroup(constant.PubSubChannelProcessIngestion),
	)

	_ = app.Subscribe(
		context.Background(),
		constant.PubSubTopicGenerateChunkEmbedding,
		handler.HandleGenerateChunkEmbeddings,
		pubsub.WithGroup(constant.PubSubChannelProcessGenerateEmbedding),
	)
}
