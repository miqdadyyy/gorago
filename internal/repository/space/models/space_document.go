package models

import (
	"github.com/guregu/null/v5"
	"time"
)

type (
	SpaceDocument struct {
		ID                  int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
		SpaceID             int64      `gorm:"column:space_id;index"              json:"space_id"`
		FileName            string     `gorm:"column:file_name"                   json:"file_name"`
		FilePath            string     `gorm:"column:file_path"                   json:"file_path"`
		FileSize            int64      `gorm:"column:file_size"                   json:"file_size"`
		TotalPages          int        `gorm:"column:total_pages"                 json:"total_pages"`
		IngestionStatus     int        `gorm:"column:ingestion_status;index"      json:"ingestion_status"`
		IngestionStartAt    *time.Time `gorm:"column:ingestion_start_at"          json:"ingestion_start_at"`
		IngestionFinishedAt *time.Time `gorm:"column:ingestion_finished_at"       json:"ingestion_finished_at"`
		CreatedAt           *time.Time `gorm:"column:created_at"                  json:"created_at"`
		UpdatedAt           *time.Time `gorm:"column:updated_at"                  json:"updated_at"`
	}

	GetSpaceDocumentPayload struct {
		SpaceID          null.Int64
		SpaceDocumentIDs []int64
		IngestionStatus  null.Int
	}
)
