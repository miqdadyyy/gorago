package entity

import (
	spaceucm "github.com/miqdadyyy/gorago/internal/usecase/space/models"
	"mime/multipart"
	"time"
)

type (
	GetSpaceListResponse struct {
		Spaces []spaceucm.SpaceListItem `json:"spaces"`
	}

	CreateNewSpaceRequest struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	CreateNewSpaceResponse struct {
	}

	GetSpaceDetailRequest struct {
		ID int64 `json:"id"`
	}

	GetSpaceDetailResponse struct {
		ID            int64                              `json:"id"`
		Name          string                             `json:"name"`
		Description   string                             `json:"description"`
		TotalDocument int64                              `json:"total_document"`
		Documents     []spaceucm.SpaceDetailDocumentList `json:"documents"`
		CreatedAt     *time.Time                         `json:"created_at"`
		UpdatedAt     *time.Time                         `json:"updated_at"`
	}

	UploadSpaceDocumentRequest struct {
		SpaceID int64                   `json:"space_id"`
		Files   []*multipart.FileHeader `json:"files"`
	}

	UploadSpaceDocumentResponse struct {
	}

	DeleteSpaceRequest struct {
		ID int64 `json:"id"`
	}

	DeleteSpaceResponse struct {
	}

	DeleteSpaceDocumentRequest struct {
		SpaceID    int64 `json:"space_id"`
		DocumentID int64 `json:"document_id"`
	}

	DeleteSpaceDocumentResponse struct {
	}

	GetDocumentStatusStreamRequest struct {
		SpaceID int64 `json:"space_id"`
	}

	DocumentStatusEvent struct {
		DocumentID      int64  `json:"document_id"`
		IngestionStatus int    `json:"ingestion_status"`
		TotalPages      int    `json:"total_pages"`
		FileName        string `json:"file_name"`
	}
)
