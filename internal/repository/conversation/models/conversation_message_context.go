package models

import (
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
	"time"
)

type (
	ConversationMessageContext struct {
		ID                   int64      `gorm:"column:id;primaryKey;autoIncrement"   json:"id"`
		SpaceID              int64      `gorm:"column:space_id;index"                json:"space_id"`
		ConversationID       int64      `gorm:"column:conversation_id;index"         json:"conversation_id"`
		MessageID            int64      `gorm:"column:message_id;index"              json:"message_id"`
		SpaceDocumentChunkID int64      `gorm:"column:space_document_chunk_id;index" json:"space_document_chunk_id"`
		CreatedAt            *time.Time `gorm:"column:created_at"                    json:"created_at"`
		UpdatedAt            *time.Time `gorm:"column:updated_at"                    json:"updated_at"`

		SpaceDocumentChunk *spacerpm.SpaceDocumentChunk `gorm:"foreignKey:SpaceDocumentChunkID" json:"space_document_chunk"`
	}
)
