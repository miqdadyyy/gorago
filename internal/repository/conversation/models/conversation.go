package models

import "time"

type (
	Conversation struct {
		ID        int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
		SpaceID   int64      `gorm:"column:space_id;index"              json:"space_id"`
		Title     string     `gorm:"column:title"                       json:"title"`
		CreatedAt *time.Time `gorm:"column:created_at"                  json:"created_at"`
		UpdatedAt *time.Time `gorm:"column:updated_at"                  json:"updated_at"`

		Messages []*ConversationMessage `gorm:"foreignKey:ConversationID" json:"messages"`
	}
)
