package entity

import (
	conversationucm "github.com/miqdadyyy/gorago/internal/usecase/conversation/models"
	"time"
)

type (
	GetConversationListRequest struct {
		SpaceID int64 `json:"space_id"`
	}

	GetConversationListResponse struct {
		Conversations []GetConversationListItem `json:"conversations"`
	}

	GetConversationListItem struct {
		ID        int64      `json:"id"`
		Title     string     `json:"title"`
		CreatedAt *time.Time `json:"created_at"`
		UpdatedAt *time.Time `json:"updated_at"`
	}

	CreateNewConversationRequest struct {
		SpaceID int64 `json:"space_id"`
	}

	CreateNewConversationResponse struct {
		ConversationID int64 `json:"conversation_id"`
	}

	GetConversationDetailRequest struct {
		ConversationID int64 `json:"conversation_id"`
	}

	GetConversationDetailResponse struct {
		Title     string                                    `json:"title"`
		Messages  []conversationucm.ConversationMessageItem `json:"messages"`
		CreatedAt *time.Time                                `json:"created_at"`
		UpdatedAt *time.Time                                `json:"updated_at"`
	}

	SendMessageRequest struct {
		ConversationID int64  `json:"conversation_id"`
		Content        string `json:"content"`
	}

	SendMessageResponse struct {
		Message conversationucm.ConversationMessageItem `json:"message"`
	}
)
