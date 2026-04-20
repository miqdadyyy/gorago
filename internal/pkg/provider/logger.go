package provider

import (
	"github.com/miqdadyyy/gorago/internal/constant"
	"github.com/miqdadyyy/gorago/internal/pkg/config"
	"github.com/miqdadyyy/gorago/internal/pkg/log"
)

func ProvideCLILogger(cfg config.Config) *log.Logger {
	return log.InitLogger(
		cfg,
		[]constant.ContextKey{constant.ContextRequestUUID, constant.ContextRequestStartTime},
		"cli",
	)
}

func ProvideWorkerLogger(cfg config.Config) *log.Logger {
	return log.InitLogger(cfg, []constant.ContextKey{
		constant.ContextWorkerConsumerName,
		constant.ContextWorkerMessageID,
		constant.ContextRequestStartTime,
		constant.ContextRequestFinishTime,
	}, "worker")
}

func ProvideHttpLogger(cfg config.Config) *log.Logger {
	return log.InitLogger(
		cfg,
		[]constant.ContextKey{constant.ContextRequestUUID, constant.ContextRequestStartTime},
		"http",
	)
}
