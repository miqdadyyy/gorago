package implementation

import (
	"context"
	"github.com/miqdadyyy/gorago/internal/pkg/repository"
	conversationrp "github.com/miqdadyyy/gorago/internal/repository/conversation"
	conversationrpm "github.com/miqdadyyy/gorago/internal/repository/conversation/models"
	"gorm.io/gorm"
)

type ConversationRepository struct {
	*repository.BaseRepository
}

func (r *ConversationRepository) CreateNewConversation(
	ctx context.Context,
	conversation *conversationrpm.Conversation,
	tx ...*gorm.DB,
) (err error) {
	dbInstance := r.GetDatabaseInstance(tx...)

	if err = dbInstance.Create(conversation).Error; err != nil {
		return err
	}

	return nil
}

func (r *ConversationRepository) GetConversationByID(
	ctx context.Context,
	id int64,
	opts ...repository.RepositoryOptions,
) (conversation *conversationrpm.Conversation, err error) {
	dbInstance := r.GetDatabaseInstanceWithOptions(opts...)

	if err = dbInstance.First(&conversation, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return conversation, nil
}

func (r *ConversationRepository) GetConversationsBySpaceID(
	ctx context.Context,
	spaceID int64,
) (conversations []*conversationrpm.Conversation, err error) {
	if err = r.GetDatabaseInstance().
		Where("space_id = ?", spaceID).
		Order("updated_at DESC").
		Find(&conversations).Error; err != nil {
		return nil, err
	}

	return conversations, nil
}

func (r *ConversationRepository) UpdateConversation(
	ctx context.Context,
	conversation *conversationrpm.Conversation,
	tx ...*gorm.DB,
) (err error) {
	dbInstance := r.GetDatabaseInstance(tx...)

	if err = dbInstance.Save(conversation).Error; err != nil {
		return err
	}

	return nil
}

func NewConversationRepository(
	baseRepository *repository.BaseRepository,
) conversationrp.IConversationRepository {
	return &ConversationRepository{
		BaseRepository: baseRepository,
	}
}
