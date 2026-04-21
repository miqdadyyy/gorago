package provider

import (
	"github.com/miqdadyyy/gorago/internal/pkg/chunker"
	"github.com/miqdadyyy/gorago/internal/pkg/config"
	"github.com/miqdadyyy/gorago/internal/pkg/pdf"
	"github.com/miqdadyyy/gorago/internal/pkg/pubsub"
	"github.com/miqdadyyy/gorago/internal/pkg/pubsub/nats_jetstream"
	"github.com/miqdadyyy/gorago/internal/pkg/storage"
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
	return nats_jetstream.NewNATSJetStreamPubSub(cfg)
}

func ProvideStorage(cfg config.Config) storage.IStorage {
	return storage.NewMinioS3Client(cfg.Storage)
}

func ProvideChunker(cfg config.Config) *chunker.Chunker {
	tokenizer := chunker.NewTokenizer()
	return chunker.NewChunker(tokenizer, cfg)
}

func ProvidePDF() pdf.IPDF {
	return pdf.NewPDFPoppler()
}
