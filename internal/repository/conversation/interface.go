package conversation

import (
	"context"
	"github.com/miqdadyyy/gorago/internal/pkg/repository"
	conversationrpm "github.com/miqdadyyy/gorago/internal/repository/conversation/models"
	"gorm.io/gorm"
)

type IConversationRepository interface {
	CreateNewConversation(
		ctx context.Context,
		conversation *conversationrpm.Conversation,
		tx ...*gorm.DB,
	) (err error)
	GetConversationByID(
		ctx context.Context,
		id int64,
		opts ...repository.RepositoryOptions,
	) (conversation *conversationrpm.Conversation, err error)
	GetConversationsBySpaceID(
		ctx context.Context,
		spaceID int64,
	) (conversations []*conversationrpm.Conversation, err error)
	UpdateConversation(
		ctx context.Context,
		conversation *conversationrpm.Conversation,
		tx ...*gorm.DB,
	) (err error)
}

type IConversationMessageRepository interface {
	CreateNewConversationMessage(
		ctx context.Context,
		conversationMessage *conversationrpm.ConversationMessage,
		tx ...*gorm.DB,
	) (err error)
}
