package implementation

import (
	"context"
	"github.com/gofiber/fiber/v3"
	"github.com/guregu/null/v5"
	"github.com/miqdadyyy/gorago/internal/constant"
	"github.com/miqdadyyy/gorago/internal/entity"
	"github.com/miqdadyyy/gorago/internal/pkg/embedder"
	"github.com/miqdadyyy/gorago/internal/pkg/errors"
	"github.com/miqdadyyy/gorago/internal/pkg/llm"
	"github.com/miqdadyyy/gorago/internal/pkg/log"
	"github.com/miqdadyyy/gorago/internal/pkg/repository"
	"github.com/miqdadyyy/gorago/internal/pkg/storage"
	conversationrp "github.com/miqdadyyy/gorago/internal/repository/conversation"
	conversationrpm "github.com/miqdadyyy/gorago/internal/repository/conversation/models"
	spacerp "github.com/miqdadyyy/gorago/internal/repository/space"
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
	conversationuc "github.com/miqdadyyy/gorago/internal/usecase/conversation"
	conversationucm "github.com/miqdadyyy/gorago/internal/usecase/conversation/models"
)

type ConversationUsecase struct {
	embedder                      embedder.IEmbedder
	llm                           llm.ILLM
	s3Client                      storage.IStorage
	conversationRepository        conversationrp.IConversationRepository
	conversationMessageRepository conversationrp.IConversationMessageRepository
	spaceDocumentRepository       spacerp.ISpaceDocumentRepository
	spaceDocumentChunkRepository  spacerp.ISpaceDocumentChunkRepository
}

func (u *ConversationUsecase) GetConversationList(
	ctx context.Context,
	request entity.GetConversationListRequest,
) (response entity.GetConversationListResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	conversations, err := u.conversationRepository.GetConversationsBySpaceID(ctx, request.SpaceID)
	if err != nil {
		logger.Errorf("failed to get conversations: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.Conversations = make([]entity.GetConversationListItem, 0, len(conversations))
	for _, conversation := range conversations {
		response.Conversations = append(response.Conversations, entity.GetConversationListItem{
			ID:        conversation.ID,
			Title:     conversation.Title,
			CreatedAt: conversation.CreatedAt,
			UpdatedAt: conversation.UpdatedAt,
		})
	}

	return response, nil
}

func (u *ConversationUsecase) CreateNewConversation(
	ctx context.Context,
	request entity.CreateNewConversationRequest,
) (response entity.CreateNewConversationResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	conversation := conversationrpm.Conversation{
		SpaceID: request.SpaceID,
		Title:   "New Chat",
	}

	if err := u.conversationRepository.CreateNewConversation(ctx, &conversation); err != nil {
		logger.Errorf("create conversation error: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.ConversationID = conversation.ID
	return response, nil
}

func (u *ConversationUsecase) GetConversationDetail(
	ctx context.Context,
	request entity.GetConversationDetailRequest,
) (response entity.GetConversationDetailResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	conversation, err := u.conversationRepository.GetConversationByID(
		ctx,
		request.ConversationID,
		repository.WithPreload("Messages"),
	)
	if err != nil {
		logger.Errorf("failed to get conversation: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.Title = conversation.Title
	response.CreatedAt = conversation.CreatedAt
	response.UpdatedAt = conversation.UpdatedAt
	response.Messages = make([]conversationucm.ConversationMessageItem, 0)

	for _, message := range conversation.Messages {
		response.Messages = append(response.Messages, conversationucm.ConversationMessageItem{
			Role:      message.Role,
			Content:   message.Content,
			Metadata:  message.Metadata,
			CreatedAt: message.CreatedAt,
			UpdatedAt: message.UpdatedAt,
		})
	}

	return response, nil
}

func (u *ConversationUsecase) SendMessage(
	ctx context.Context,
	request entity.SendMessageRequest,
) (response entity.SendMessageResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	conversation, err := u.conversationRepository.GetConversationByID(
		ctx,
		request.ConversationID,
		repository.WithPreload("Messages"),
	)
	if err != nil {
		logger.Errorf("failed to get conversation: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	conversationMessage := conversationrpm.ConversationMessage{
		SpaceID:        conversation.SpaceID,
		ConversationID: conversation.ID,
		Role:           constant.ConversationRoleUser,
		Content:        request.Content,
	}

	if err = u.conversationMessageRepository.CreateNewConversationMessage(ctx, &conversationMessage); err != nil {
		logger.Errorf("create conversation message error: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	// Embed query to vector
	vectorQuery, err := u.embedder.Embed(ctx, request.Content)
	if err != nil {
		logger.Errorf("failed to embed query: %v", err)
		return
	}

	// Find related vector's chunks from database
	spaceDocumentChunks, err := u.spaceDocumentChunkRepository.GetSpaceDocumentChunkByVector(
		ctx,
		spacerpm.GetSpaceDocumentByVectorPayload{
			Vector:     vectorQuery,
			SpaceID:    null.IntFrom(conversation.SpaceID),
			ScoreLimit: null.FloatFrom(0.5),
		},
	)
	if err != nil {
		logger.Errorf("failed to get space document chunks: %v", err)
		return
	}

	// Build Prompt with historical
	prompt := buildPrompt(ctx, conversation.Messages, spaceDocumentChunks, request.Content)
	llmResponse, err := u.llm.Generate(ctx, llm.GenerateRequest{
		Prompt: prompt,
		Stream: false,
	})
	if err != nil {
		logger.Errorf("failed to generate response: %v", err)
		return response, nil
	}

	llmMessageResponse := conversationrpm.ConversationMessage{
		SpaceID:        conversation.SpaceID,
		ConversationID: conversation.ID,
		Role:           constant.ConversationRoleSystem,
		Content:        llmResponse.Text,
		Metadata: conversationrpm.ConversationMessageMetadata{
			References: make([]conversationrpm.ConversationMessageMetadataReference, 0),
		},
	}

	documentIDs := make([]int64, 0)
	spaceDocumentMap := make(map[int64]*spacerpm.SpaceDocument)
	for _, spaceDocumentChunk := range spaceDocumentChunks {
		documentIDs = append(documentIDs, spaceDocumentChunk.SpaceDocumentID)
	}

	spaceDocuments, err := u.spaceDocumentRepository.GetSpaceDocuments(
		ctx,
		spacerpm.GetSpaceDocumentPayload{
			SpaceDocumentIDs: documentIDs,
		},
	)
	if err != nil {
		logger.Errorf("failed to get space documents: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	for _, spaceDocument := range spaceDocuments {
		spaceDocumentMap[spaceDocument.ID] = spaceDocument
	}

	for _, spaceDocumentChunk := range spaceDocumentChunks {
		llmMessageResponse.Metadata.References = append(
			llmMessageResponse.Metadata.References,
			conversationrpm.ConversationMessageMetadataReference{
				PageNumber:   spaceDocumentChunk.PageNumber,
				VerbatimText: spaceDocumentChunk.Content,
				DocumentURL: u.s3Client.GetObjectURL(
					ctx,
					spaceDocumentMap[spaceDocumentChunk.SpaceDocumentID].FilePath,
				),
			},
		)
	}

	if err = u.conversationMessageRepository.CreateNewConversationMessage(ctx, &llmMessageResponse); err != nil {
		logger.Errorf("create conversation message error: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.Message = conversationucm.ConversationMessageItem{
		Role:      llmMessageResponse.Role,
		Content:   llmMessageResponse.Content,
		CreatedAt: llmMessageResponse.CreatedAt,
		UpdatedAt: llmMessageResponse.UpdatedAt,
	}

	logger.Info("LLM Response:", llmResponse.Text)
	return response, nil
}

func NewConversationUsecase(
	embedder embedder.IEmbedder,
	llm llm.ILLM,
	s3Client storage.IStorage,
	conversationRepository conversationrp.IConversationRepository,
	conversationMessageRepository conversationrp.IConversationMessageRepository,
	spaceDocumentRepository spacerp.ISpaceDocumentRepository,
	spaceDocumentChunkRepository spacerp.ISpaceDocumentChunkRepository,
) conversationuc.IConversationUsecase {
	return &ConversationUsecase{
		embedder:                      embedder,
		llm:                           llm,
		s3Client:                      s3Client,
		conversationRepository:        conversationRepository,
		conversationMessageRepository: conversationMessageRepository,
		spaceDocumentRepository:       spaceDocumentRepository,
		spaceDocumentChunkRepository:  spaceDocumentChunkRepository,
	}
}
