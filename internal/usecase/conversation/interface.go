package conversation

import (
	"context"
	"github.com/miqdadyyy/gorago/internal/entity"
	"github.com/miqdadyyy/gorago/internal/pkg/errors"
)

type IConversationUsecase interface {
	GetConversationList(
		ctx context.Context,
		request entity.GetConversationListRequest,
	) (response entity.GetConversationListResponse, err errors.IError)
	CreateNewConversation(
		ctx context.Context,
		request entity.CreateNewConversationRequest,
	) (response entity.CreateNewConversationResponse, err errors.IError)
	GetConversationDetail(
		ctx context.Context,
		request entity.GetConversationDetailRequest,
	) (response entity.GetConversationDetailResponse, errs errors.IError)
	SendMessage(
		ctx context.Context,
		request entity.SendMessageRequest,
	) (<-chan entity.SSEEvent, errors.IError)
	SendMessageSync(
		ctx context.Context,
		request entity.SendMessageRequest,
	) (entity.SendMessageSyncResponse, errors.IError)
}
