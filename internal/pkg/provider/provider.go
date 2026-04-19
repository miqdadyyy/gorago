package provider

import (
	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub/nats_jetstream"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub/nsq"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub/redis"
	"os"
)

func ProvideConfig() config.Config {
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		environment = "local"
	}

	return config.GetConfig(environment)
}

func ProvidePubSub(cfg config.Config) pubsub.IPubSub {
	switch cfg.WorkerApp.Provider {
	case constant.WorkerProviderNSQ:
		return nsq.NewNSQPubSub(cfg)
	case constant.WorkerProviderRedis:
		return redis.NewRedisPubSub(cfg)
	case constant.WorkerProviderNATS:
		return nats_jetstream.NewNATSJetStreamPubSub(cfg)
	}

	panic("Invalid PubSub provider")
}
