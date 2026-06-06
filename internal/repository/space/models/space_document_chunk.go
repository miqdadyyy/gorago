package models

import (
	"github.com/guregu/null/v5"
	"github.com/pgvector/pgvector-go"
	"time"
)

type (
	SpaceDocumentChunk struct {
		ID                       int64            `gorm:"column:id;primaryKey;autoIncrement"         json:"id"`
		SpaceID                  int64            `gorm:"column:space_id;index"                      json:"space_id"`
		SpaceDocumentID          int64            `gorm:"column:space_document_id;index"             json:"space_document_id"`
		SpaceDocumentIngestionID int64            `gorm:"column:space_document_ingestion_id;index"   json:"space_document_ingestion_id"`
		ChunkIndex               int              `gorm:"column:chunk_index"                         json:"chunk_index"`
		PageNumber               int              `gorm:"column:page_number"                         json:"page_number"`
		Content                  string           `gorm:"column:content"                             json:"content"`
		TokenCount               int              `gorm:"column:token_count"                         json:"token_count"`
		Embedding                *pgvector.Vector `gorm:"column:embedding;type:vector(768);nullable" json:"embedding"`
		Metadata                 any              `gorm:"column:metadata;type:json"                  json:"metadata"`
		IngestionStatus          int              `gorm:"column:ingestion_status;index"              json:"ingestion_status"`
		CreatedAt                *time.Time       `gorm:"column:created_at"                          json:"created_at"`
		UpdatedAt                *time.Time       `gorm:"column:updated_at"                          json:"updated_at"`
	}

	GetSpaceDocumentChunkPayload struct {
		SpaceID                  null.Int64
		SpaceDocumentID          null.Int64
		SpaceDocumentIngestionID null.Int64
		Status                   null.Int
	}

	GetSpaceDocumentByVectorPayload struct {
		Vector     []float32
		Limit      null.Int
		SpaceID    null.Int64
		ScoreLimit null.Float
	}
)
