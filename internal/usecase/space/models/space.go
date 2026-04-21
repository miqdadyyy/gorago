package models

import "time"

type (
	SpaceListItem struct {
		ID            int64      `json:"id"`
		Name          string     `json:"name"`
		Description   string     `json:"description"`
		TotalDocument int64      `json:"total_document"`
		CreatedAt     *time.Time `json:"created_at"`
		UpdatedAt     *time.Time `json:"updated_at"`
	}

	SpaceDetailDocumentList struct {
		ID              int64      `json:"id"`
		Name            string     `json:"name"`
		FileSize        int64      `json:"file_size"`
		TotalPages      int        `json:"total_pages"`
		IngestionStatus int        `json:"ingestion_status"`
		CreatedAt       *time.Time `json:"created_at"`
		UpdatedAt       *time.Time `json:"updated_at"`
	}
)
