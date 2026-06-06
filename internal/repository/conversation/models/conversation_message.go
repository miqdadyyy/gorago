package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type (
	ConversationMessage struct {
		ID             int64                       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
		SpaceID        int64                       `gorm:"column:space_id;index"              json:"space_id"`
		ConversationID int64                       `gorm:"column:conversation_id;index"       json:"conversation_id"`
		Role           string                      `gorm:"column:role"                        json:"role"`
		Content        string                      `gorm:"column:content"                     json:"content"`
		Metadata       ConversationMessageMetadata `gorm:"column:metadata;type:json"          json:"metadata"`
		Status         int                         `gorm:"column:status;index"                json:"status"`
		CreatedAt      *time.Time                  `gorm:"column:created_at"                  json:"created_at"`
		UpdatedAt      *time.Time                  `gorm:"column:updated_at"                  json:"updated_at"`

		MessageContexts []ConversationMessageContext `gorm:"foreignKey:MessageID" json:"message_contexts"`
	}

	ConversationMessageMetadata struct {
		References []ConversationMessageMetadataReference `json:"references"`
	}

	ConversationMessageMetadataReference struct {
		PageNumber   int    `json:"page_number"`
		VerbatimText string `json:"verbatim_text"`
		DocumentURL  string `json:"document_url"`
	}
)

func (cmm *ConversationMessageMetadata) Scan(value interface{}) error {
	if value == nil {
		*cmm = ConversationMessageMetadata{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal ConversationMessageMetadata")
	}

	return json.Unmarshal(bytes, cmm)
}

func (cmm *ConversationMessageMetadata) Value() (driver.Value, error) {
	if cmm == nil {
		return nil, nil
	}
	return json.Marshal(cmm)
}
