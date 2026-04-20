package models

import "time"

type (
	ConversationChat struct {
		ID             int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
		SpaceID        int64      `gorm:"column:space_id;index"              json:"space_id"`
		ConversationID int64      `gorm:"column:conversation_id;index"       json:"conversation_id"`
		Role           string     `gorm:"column:role"                        json:"role"`
		Metadata       any        `gorm:"column:metadata;type:json"          json:"metadata"`
		Status         int        `gorm:"column:status;index"                json:"status"`
		CreatedAt      *time.Time `gorm:"column:created_at"                  json:"created_at"`
		UpdatedAt      *time.Time `gorm:"column:updated_at"                  json:"updated_at"`
	}
)
