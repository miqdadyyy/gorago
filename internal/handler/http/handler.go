package http

import (
	"github.com/miqdadyyy/gorago/internal/pkg/log"
	conversationuc "github.com/miqdadyyy/gorago/internal/usecase/conversation"
	"github.com/miqdadyyy/gorago/internal/usecase/example"
	spaceuc "github.com/miqdadyyy/gorago/internal/usecase/space"
)

type Handler struct {
	logger              *log.Logger
	exampleUsecase      example.IExampleUsecase
	conversationUsecase conversationuc.IConversationUsecase
	spaceUsecase        spaceuc.ISpaceUsecase
}

func NewHandler(
	logger *log.Logger,
	exampleUsecase example.IExampleUsecase,
	conversationUsecase conversationuc.IConversationUsecase,
	spaceUsecase spaceuc.ISpaceUsecase,
) *Handler {
	return &Handler{
		logger:              logger,
		exampleUsecase:      exampleUsecase,
		conversationUsecase: conversationUsecase,
		spaceUsecase:        spaceUsecase,
	}
}
