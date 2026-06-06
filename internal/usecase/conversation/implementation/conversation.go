package implementation

import (
	"context"
	"fmt"
	"strings"
	"time"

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
) (<-chan entity.SSEEvent, errors.IError) {
	logger := log.WithContext(ctx)

	// Validate synchronously — fetch conversation
	conversation, err := u.conversationRepository.GetConversationByID(
		ctx,
		request.ConversationID,
		repository.WithPreload("Messages"),
	)
	if err != nil {
		logger.Errorf("failed to get conversation: %v", err)
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	// Save user message synchronously
	conversationMessage := conversationrpm.ConversationMessage{
		SpaceID:        conversation.SpaceID,
		ConversationID: conversation.ID,
		Role:           constant.ConversationRoleUser,
		Content:        request.Content,
	}

	if err = u.conversationMessageRepository.CreateNewConversationMessage(ctx, &conversationMessage); err != nil {
		logger.Errorf("create conversation message error: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	ch := make(chan entity.SSEEvent, 32)

	go func() {
		defer close(ch)
		defer func() {
			if r := recover(); r != nil {
				logger.Errorf("panic in SendMessage goroutine: %v", r)
				ch <- entity.SSEEvent{
					Type: entity.SSEEventTypeError,
					Data: map[string]string{"message": fmt.Sprintf("internal error: %v", r)},
				}
			}
		}()

		// Phase: searching
		ch <- entity.SSEEvent{
			Type: entity.SSEEventTypeStatus,
			Data: map[string]string{"phase": "searching"},
		}

		vectorQuery, err := u.embedder.Embed(ctx, request.Content)
		if err != nil {
			logger.Errorf("failed to embed query: %v", err)
			ch <- entity.SSEEvent{
				Type: entity.SSEEventTypeError,
				Data: map[string]string{"message": fmt.Sprintf("embedding failed: %v", err)},
			}
			return
		}

		spaceDocumentChunks, err := u.spaceDocumentChunkRepository.GetSpaceDocumentChunkByVector(
			ctx,
			spacerpm.GetSpaceDocumentByVectorPayload{
				Vector:  vectorQuery,
				SpaceID: null.IntFrom(conversation.SpaceID),
				Limit:   null.IntFrom(15),
			},
		)
		if err != nil {
			logger.Errorf("failed to get space document chunks: %v", err)
			ch <- entity.SSEEvent{
				Type: entity.SSEEventTypeError,
				Data: map[string]string{"message": fmt.Sprintf("search failed: %v", err)},
			}
			return
		}

		prompt := buildPrompt(ctx, conversation.Messages, spaceDocumentChunks, request.Content)

		// Phase: generating
		ch <- entity.SSEEvent{
			Type: entity.SSEEventTypeStatus,
			Data: map[string]string{"phase": "generating"},
		}

		tokenCh, err := u.llm.GenerateStream(ctx, llm.GenerateRequest{
			Prompt: prompt,
			Stream: true,
		})
		if err != nil {
			logger.Errorf("failed to start LLM stream: %v", err)
			ch <- entity.SSEEvent{
				Type: entity.SSEEventTypeError,
				Data: map[string]string{"message": fmt.Sprintf("generation failed: %v", err)},
			}
			return
		}

		// Stream tokens, accumulate full content
		var fullContent strings.Builder
		for chunk := range tokenCh {
			if chunk.Err != nil {
				logger.Errorf("LLM stream error: %v", chunk.Err)
				ch <- entity.SSEEvent{
					Type: entity.SSEEventTypeError,
					Data: map[string]string{"message": fmt.Sprintf("generation error: %v", chunk.Err)},
				}
				return
			}

			if chunk.Content != "" {
				fullContent.WriteString(chunk.Content)
				ch <- entity.SSEEvent{
					Type: entity.SSEEventTypeToken,
					Data: map[string]string{"content": chunk.Content},
				}
			}
		}

		// Parse cited source indices from LLM response (e.g., [Source 1], [Source 3])
		responseText := fullContent.String()
		citedIndices := parseCitedSources(responseText)

		// Filter chunks to only those cited; fall back to all if none cited
		citedChunks := spaceDocumentChunks
		if len(citedIndices) > 0 {
			citedChunks = make([]*spacerpm.SpaceDocumentChunk, 0)
			for idx, chunk := range spaceDocumentChunks {
				if citedIndices[idx+1] { // source numbers are 1-based
					citedChunks = append(citedChunks, chunk)
				}
			}
			if len(citedChunks) == 0 {
				citedChunks = spaceDocumentChunks // fallback
			}
		}

		// Build references from cited chunks
		llmMessageResponse := conversationrpm.ConversationMessage{
			SpaceID:        conversation.SpaceID,
			ConversationID: conversation.ID,
			Role:           constant.ConversationRoleSystem,
			Content:        responseText,
			Metadata: conversationrpm.ConversationMessageMetadata{
				References: make([]conversationrpm.ConversationMessageMetadataReference, 0),
			},
		}

		documentIDs := make([]int64, 0)
		spaceDocumentMap := make(map[int64]*spacerpm.SpaceDocument)
		for _, chunk := range citedChunks {
			documentIDs = append(documentIDs, chunk.SpaceDocumentID)
		}

		spaceDocuments, err := u.spaceDocumentRepository.GetSpaceDocuments(
			ctx,
			spacerpm.GetSpaceDocumentPayload{
				SpaceDocumentIDs: documentIDs,
			},
		)
		if err != nil {
			logger.Errorf("failed to get space documents: %v", err)
			ch <- entity.SSEEvent{
				Type: entity.SSEEventTypeError,
				Data: map[string]string{"message": fmt.Sprintf("failed to build references: %v", err)},
			}
			return
		}

		for _, spaceDocument := range spaceDocuments {
			spaceDocumentMap[spaceDocument.ID] = spaceDocument
		}

		for _, chunk := range citedChunks {
			llmMessageResponse.Metadata.References = append(
				llmMessageResponse.Metadata.References,
				conversationrpm.ConversationMessageMetadataReference{
					PageNumber:   chunk.PageNumber,
					VerbatimText: chunk.Content,
					DocumentURL: u.s3Client.GetObjectURL(
						ctx,
						spaceDocumentMap[chunk.SpaceDocumentID].FilePath,
					),
				},
			)
		}

		if err = u.conversationMessageRepository.CreateNewConversationMessage(ctx, &llmMessageResponse); err != nil {
			logger.Errorf("create conversation message error: %s", err.Error())
			ch <- entity.SSEEvent{
				Type: entity.SSEEventTypeError,
				Data: map[string]string{"message": fmt.Sprintf("failed to save message: %v", err)},
			}
			return
		}

		// Send done event with full message
		ch <- entity.SSEEvent{
			Type: entity.SSEEventTypeDone,
			Data: map[string]any{
				"message": conversationucm.ConversationMessageItem{
					Role:      llmMessageResponse.Role,
					Content:   llmMessageResponse.Content,
					Metadata:  llmMessageResponse.Metadata,
					CreatedAt: llmMessageResponse.CreatedAt,
					UpdatedAt: llmMessageResponse.UpdatedAt,
				},
			},
		}

		// Generate title on first message (conversation had no previous messages)
		if len(conversation.Messages) == 0 {
			u.generateAndUpdateTitle(ctx, ch, conversation.ID, request.Content)
		}

		logger.Info("LLM streaming response completed")
	}()

	return ch, nil
}

func (u *ConversationUsecase) SendMessageSync(
	ctx context.Context,
	request entity.SendMessageRequest,
) (response entity.SendMessageSyncResponse, errs errors.IError) {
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

	// Save user message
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

	// Embed query for vector search
	vectorQuery, err := u.embedder.Embed(ctx, request.Content)
	if err != nil {
		logger.Errorf("failed to embed query: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	spaceDocumentChunks, err := u.spaceDocumentChunkRepository.GetSpaceDocumentChunkByVector(
		ctx,
		spacerpm.GetSpaceDocumentByVectorPayload{
			Vector:  vectorQuery,
			SpaceID: null.IntFrom(conversation.SpaceID),
			Limit:   null.IntFrom(15),
		},
	)
	if err != nil {
		logger.Errorf("failed to get space document chunks: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	prompt := buildPrompt(ctx, conversation.Messages, spaceDocumentChunks, request.Content)

	// Generate response synchronously
	llmResponse, err := u.llm.Generate(ctx, llm.GenerateRequest{
		Prompt: prompt,
	})
	if err != nil {
		logger.Errorf("failed to generate LLM response: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	responseText := llmResponse.Text

	// Parse cited source indices
	citedIndices := parseCitedSources(responseText)
	citedChunks := spaceDocumentChunks
	if len(citedIndices) > 0 {
		citedChunks = make([]*spacerpm.SpaceDocumentChunk, 0)
		for idx, chunk := range spaceDocumentChunks {
			if citedIndices[idx+1] {
				citedChunks = append(citedChunks, chunk)
			}
		}
		if len(citedChunks) == 0 {
			citedChunks = spaceDocumentChunks
		}
	}

	// Build references
	llmMessageResponse := conversationrpm.ConversationMessage{
		SpaceID:        conversation.SpaceID,
		ConversationID: conversation.ID,
		Role:           constant.ConversationRoleSystem,
		Content:        responseText,
		Metadata: conversationrpm.ConversationMessageMetadata{
			References: make([]conversationrpm.ConversationMessageMetadataReference, 0),
		},
	}

	documentIDs := make([]int64, 0)
	spaceDocumentMap := make(map[int64]*spacerpm.SpaceDocument)
	for _, chunk := range citedChunks {
		documentIDs = append(documentIDs, chunk.SpaceDocumentID)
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

	for _, chunk := range citedChunks {
		llmMessageResponse.Metadata.References = append(
			llmMessageResponse.Metadata.References,
			conversationrpm.ConversationMessageMetadataReference{
				PageNumber:   chunk.PageNumber,
				VerbatimText: chunk.Content,
				DocumentURL: u.s3Client.GetObjectURL(
					ctx,
					spaceDocumentMap[chunk.SpaceDocumentID].FilePath,
				),
			},
		)
	}

	if err = u.conversationMessageRepository.CreateNewConversationMessage(ctx, &llmMessageResponse); err != nil {
		logger.Errorf("create conversation message error: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	// Generate title on first message
	if len(conversation.Messages) == 0 {
		u.generateAndUpdateTitleSync(ctx, conversation.ID, request.Content)
	}

	response.Message = conversationucm.ConversationMessageItem{
		Role:      llmMessageResponse.Role,
		Content:   llmMessageResponse.Content,
		Metadata:  llmMessageResponse.Metadata,
		CreatedAt: llmMessageResponse.CreatedAt,
		UpdatedAt: llmMessageResponse.UpdatedAt,
	}

	return response, nil
}

func (u *ConversationUsecase) generateAndUpdateTitleSync(
	ctx context.Context,
	conversationID int64,
	userMessage string,
) {
	logger := log.WithContext(ctx)
	logger.Infof("generating title (sync) for conversation %d", conversationID)

	titleCtx, titleCancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer titleCancel()

	titlePrompt := fmt.Sprintf(
		`Generate a short, concise title (max 6 words) for a conversation that starts with this user message. Return ONLY the title, no quotes, no explanation.

User message: %s`, userMessage)

	var title string
	titleResponse, err := u.llm.Generate(titleCtx, llm.GenerateRequest{
		Prompt:    titlePrompt,
		MaxTokens: 30,
	})
	if err != nil {
		logger.Errorf("failed to generate title via LLM: %v, falling back to truncation", err)
		title = userMessage
		if len(title) > 50 {
			title = title[:50] + "..."
		}
	} else {
		title = strings.TrimSpace(titleResponse.Text)
		logger.Infof("LLM generated title (sync): %q", title)
	}

	if title == "" {
		title = userMessage
		if len(title) > 50 {
			title = title[:50] + "..."
		}
	}

	if len(title) > 100 {
		title = title[:100]
	}

	conversation, err := u.conversationRepository.GetConversationByID(ctx, conversationID)
	if err != nil {
		logger.Errorf("failed to get conversation for title update: %v", err)
		return
	}

	conversation.Title = title
	if err = u.conversationRepository.UpdateConversation(ctx, conversation); err != nil {
		logger.Errorf("failed to update conversation title: %v", err)
		return
	}

	logger.Infof("conversation %d title updated (sync) to: %q", conversationID, title)
}

func (u *ConversationUsecase) generateAndUpdateTitle(
	ctx context.Context,
	ch chan<- entity.SSEEvent,
	conversationID int64,
	userMessage string,
) {
	logger := log.WithContext(ctx)
	logger.Infof("generating title for conversation %d", conversationID)

	// Use a separate context with timeout so title generation doesn't hang the stream
	titleCtx, titleCancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer titleCancel()

	titlePrompt := fmt.Sprintf(
		`Generate a short, concise title (max 6 words) for a conversation that starts with this user message. Return ONLY the title, no quotes, no explanation.

User message: %s`, userMessage)

	var title string
	titleResponse, err := u.llm.Generate(titleCtx, llm.GenerateRequest{
		Prompt:    titlePrompt,
		MaxTokens: 30,
	})
	if err != nil {
		logger.Errorf("failed to generate title via LLM: %v, falling back to truncation", err)
		// Fallback: truncate user message
		title = userMessage
		if len(title) > 50 {
			title = title[:50] + "..."
		}
	} else {
		title = strings.TrimSpace(titleResponse.Text)
		logger.Infof("LLM generated title: %q", title)
	}

	if title == "" {
		// Final fallback
		title = userMessage
		if len(title) > 50 {
			title = title[:50] + "..."
		}
	}

	// Limit title length
	if len(title) > 100 {
		title = title[:100]
	}

	conversation, err := u.conversationRepository.GetConversationByID(ctx, conversationID)
	if err != nil {
		logger.Errorf("failed to get conversation for title update: %v", err)
		return
	}

	conversation.Title = title
	if err = u.conversationRepository.UpdateConversation(ctx, conversation); err != nil {
		logger.Errorf("failed to update conversation title: %v", err)
		return
	}

	logger.Infof("conversation %d title updated to: %q", conversationID, title)
	ch <- entity.SSEEvent{
		Type: entity.SSEEventTypeTitleUpdate,
		Data: map[string]string{"title": title},
	}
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
