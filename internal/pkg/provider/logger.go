package provider

import (
	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
)

func ProvideCLILogger(cfg config.Config) *log.Logger {
	return log.InitLogger(
		cfg,
		[]constant.ContextKey{constant.ContextRequestUUID, constant.ContextRequestStartTime},
		"cli",
	)
}

func ProvideNsqLogger(cfg config.Config) *log.Logger {
	return log.InitLogger(cfg, []constant.ContextKey{
		constant.ContextWorkerConsumerName,
		constant.ContextWorkerMessageID,
		constant.ContextRequestStartTime,
		constant.ContextRequestFinishTime,
	}, "nsq")
}

func ProvideCronLogger(cfg config.Config) *log.Logger {
	return log.InitLogger(
		cfg,
		[]constant.ContextKey{constant.ContextRequestUUID, constant.ContextRequestStartTime},
		"cron",
	)
}

func ProvideGrpcLogger(cfg config.Config) *log.Logger {
	return log.InitLogger(
		cfg,
		[]constant.ContextKey{
			constant.ContextRequestUUID,
			constant.ContextRequestStartTime,
			constant.ContextRequestFinishTime,
		},
		"grpc",
	)
}

func ProvideHttpLogger(cfg config.Config) *log.Logger {
	return log.InitLogger(
		cfg,
		[]constant.ContextKey{constant.ContextRequestUUID, constant.ContextRequestStartTime},
		"http",
	)
}
