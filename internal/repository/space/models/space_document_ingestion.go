package models

import (
	"github.com/guregu/null/v5"
	"time"
)

type (
	SpaceDocumentIngestion struct {
		ID              int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
		SpaceID         int64      `gorm:"column:space_id;index"              json:"space_id"`
		SpaceDocumentID int64      `gorm:"column:space_document_id;index"     json:"space_document_id"`
		StartedAt       *time.Time `gorm:"column:started_at"                  json:"started_at"`
		FinishedAt      *time.Time `gorm:"column:finished_at"                 json:"finished_at"`
		EmbeddingModel  string     `gorm:"column:embedding_model"             json:"embedding_model"`
		ChunkCount      int        `gorm:"column:chunk_count"                 json:"chunk_count"`
		IngestionStatus int        `gorm:"column:ingestion_status;index"      json:"ingestion_status"`
		CreatedAt       *time.Time `gorm:"column:created_at"                  json:"created_at"`
		UpdatedAt       *time.Time `gorm:"column:updated_at"                  json:"updated_at"`
	}

	GetSpaceDocumentIngestionPayload struct {
		SpaceID         null.Int64
		SpaceDocumentID null.Int64
		Status          null.Int
	}
)
