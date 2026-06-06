package models

import "time"

type (
	ConversationMessageItem struct {
		Role      string     `json:"role"`
		Content   string     `json:"content"`
		Metadata  any        `json:"metadata"`
		CreatedAt *time.Time `json:"created_at"`
		UpdatedAt *time.Time `json:"updated_at"`
	}
)
