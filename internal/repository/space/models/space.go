package models

import "time"

type (
	Space struct {
		ID             int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
		Name           string     `gorm:"column:name" json:"name"`
		Description    string     `gorm:"column:description" json:"description"`
		TotalDocuments int64      `gorm:"column:total_documents" json:"total_documents"`
		CreatedAt      *time.Time `gorm:"column:created_at" json:"created_at"`
		UpdatedAt      *time.Time `gorm:"column:updated_at" json:"updated_at"`
	}
)
