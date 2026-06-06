package provider

import (
	"fmt"
	"github.com/golang-migrate/migrate/v4"
	postgresmigrate "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/miqdadyyy/gorago/internal/pkg/cache"
	"github.com/miqdadyyy/gorago/internal/pkg/config"
	"github.com/miqdadyyy/gorago/internal/pkg/embedder"
	ollama_embedder "github.com/miqdadyyy/gorago/internal/pkg/embedder/ollama"
	"github.com/miqdadyyy/gorago/internal/pkg/encryption"
	"github.com/miqdadyyy/gorago/internal/pkg/llm"
	"github.com/miqdadyyy/gorago/internal/pkg/llm/ollama"
	conversationrpm "github.com/miqdadyyy/gorago/internal/repository/conversation/models"
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/plugin/dbresolver"
)

func ProvideDatabase(cfg config.Config) *gorm.DB {
	if cfg.Database.Driver == "sqlite" {
		return ProvideSqliteDatabase()
	}

	// Build new DSN from environment variables if not provided
	dsn := cfg.Database.DSN
	if dsn == "" {
		dsn = fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%d",
			cfg.Database.Host,
			cfg.Database.Username,
			cfg.Database.Password,
			cfg.Database.DatabaseName,
			cfg.Database.Port,
		)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic("failed to connect to database")
	}
	//_ = db.Migrator().DropTable(
	//	&spacerpm.Space{},
	//	&spacerpm.SpaceDocument{},
	//	&spacerpm.SpaceDocumentIngestion{},
	//	&spacerpm.SpaceDocumentChunk{},
	//)

	_ = db.AutoMigrate(
		&conversationrpm.Conversation{},
		&conversationrpm.ConversationMessage{},
		&conversationrpm.ConversationMessageContext{},
		&spacerpm.Space{},
		&spacerpm.SpaceDocument{},
		&spacerpm.SpaceDocumentIngestion{},
		&spacerpm.SpaceDocumentChunk{},
	)

	if len(cfg.Database.Replicas) > 0 {
		var replicaDialectors []gorm.Dialector

		for _, replicaDsn := range cfg.Database.Replicas {
			replicaDialectors = append(replicaDialectors, postgres.Open(replicaDsn))
		}

		if err := db.Use(dbresolver.Register(dbresolver.Config{
			Replicas: replicaDialectors,
			Policy:   dbresolver.RandomPolicy{},
		})); err != nil {
			panic("failed to connect to replicas")
		}
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic("failed to connect to database: SQLDB")
	}

	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConnections)
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConnections)

	return db
}

func ProvideMigrationInstance(cfg config.Config) *migrate.Migrate {
	db := ProvideDatabase(cfg)
	sqlDb, err := db.DB()
	if err != nil {
		panic(err)
	}

	driver, err := postgresmigrate.WithInstance(sqlDb, &postgresmigrate.Config{})
	if err != nil {
		panic(err)
	}

	migrationInstance, err := migrate.NewWithDatabaseInstance(
		"file://tools/migrations",
		"postgres",
		driver,
	)
	if err != nil {
		panic(err)
	}

	return migrationInstance
}

func ProvideSqliteDatabase() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("storage/driverpay.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
	})
	if err != nil {
		panic("failed to connect to SQLite database")
	}

	// Auto migrate all models here
	//_ = db.AutoMigrate()

	return db
}

func ProvideCacheClient(cfg config.Config) cache.ICache {
	cacheClient, err := cache.ConnectRedisCache(cfg.Redis)
	if err != nil {
		panic(err)
	}

	return cacheClient
}

func ProvideEmbedder(cfg config.Config) embedder.IEmbedder {
	return ollama_embedder.NewOllamaEmbedder(cfg)
}

func ProvideLLM(cfg config.Config) llm.ILLM {
	return ollama.NewOllamaLLM(cfg.LLM.Ollama)
}

func ProvideEncryptionProvider(cfg config.Config) encryption.IEncryptionProvider {
	return encryption.NewAESEncryptionProvider(cfg)
}
