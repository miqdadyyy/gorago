package entity

type (
	ProcessDocumentIngestionRequest struct {
		SpaceDocumentID int64 `json:"space_document_id"`
	}

	ProcessDocumentIngestionResponse struct {
		TotalPages int `json:"total_pages"`
		Status     int `json:"status"`
	}

	ProcessDocumentPageIngestionRequest struct {
		SpaceDocumentID   int64  `json:"space_document_id"`
		PageNumber        int    `json:"page_number"`
		ExtractedPagePath string `json:"extracted_page_path"`
	}

	ProcessDocumentPageIngestionResponse struct {
	}

	GenerateChunkEmbeddingsRequest struct {
		SpaceDocumentChunkID int64 `json:"space_document_chunk_id"`
	}

	GenerateChunkEmbeddingsResponse struct {
	}
)
