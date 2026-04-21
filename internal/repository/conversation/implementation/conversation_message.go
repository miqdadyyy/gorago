package implementation

import (
	"context"
	"github.com/miqdadyyy/gorago/internal/pkg/repository"
	conversationrp "github.com/miqdadyyy/gorago/internal/repository/conversation"
	conversationrpm "github.com/miqdadyyy/gorago/internal/repository/conversation/models"
	"gorm.io/gorm"
)

type ConversationMessageRepository struct {
	*repository.BaseRepository
}

func (r *ConversationMessageRepository) CreateNewConversationMessage(
	ctx context.Context,
	conversationMessage *conversationrpm.ConversationMessage,
	tx ...*gorm.DB,
) (err error) {
	dbInstance := r.GetDatabaseInstance(tx...)

	if err = dbInstance.Create(conversationMessage).Error; err != nil {
		return err
	}

	return nil
}

func NewConversationMessageRepository(
	baseRepository *repository.BaseRepository,
) conversationrp.IConversationMessageRepository {
	return &ConversationMessageRepository{
		BaseRepository: baseRepository,
	}
}
