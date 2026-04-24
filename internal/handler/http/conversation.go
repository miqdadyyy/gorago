package http

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/gorago/internal/entity"
	"github.com/miqdadyyy/gorago/internal/pkg/response"
)

// GetConversationList godoc
// @Summary Get conversation list
// @Description Get all conversations in a space
// @Tags Conversation
// @Accept json
// @Produce json
// @Param id path int64 true "Space ID"
// @Success 200 {object} entity.GetConversationListResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/space/{id}/conversation [get]
func (h *Handler) GetConversationList(ctx fiber.Ctx) error {
	spaceID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(http.StatusBadRequest, "Invalid space ID", nil).Render(ctx)
	}

	req := entity.GetConversationListRequest{
		SpaceID: spaceID,
	}

	res, errs := h.conversationUsecase.GetConversationList(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "Successfully retrieved conversation list", res).Render(ctx)
}

// CreateNewConversation godoc
// @Summary Create a new conversation
// @Description Create a new conversation in a space
// @Tags Conversation
// @Accept json
// @Produce json
// @Param id path int64 true "Space ID"
// @Success 200 {object} entity.CreateNewConversationResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/space/{id}/conversation [post]
func (h *Handler) CreateNewConversation(ctx fiber.Ctx) error {
	spaceID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(http.StatusBadRequest, "Invalid space ID", nil).Render(ctx)
	}

	req := entity.CreateNewConversationRequest{
		SpaceID: spaceID,
	}

	res, errs := h.conversationUsecase.CreateNewConversation(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "Successfully created new conversation", res).Render(ctx)
}

// GetConversationDetail godoc
// @Summary Get conversation detail
// @Description Get details of a specific conversation by ID
// @Tags Conversation
// @Accept json
// @Produce json
// @Param id path int64 true "Conversation ID"
// @Success 200 {object} entity.GetConversationDetailResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/conversation/{id} [get]
func (h *Handler) GetConversationDetail(ctx fiber.Ctx) error {
	conversationID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(http.StatusBadRequest, "Invalid conversation ID", nil).Render(ctx)
	}

	req := entity.GetConversationDetailRequest{
		ConversationID: conversationID,
	}

	res, errs := h.conversationUsecase.GetConversationDetail(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "Successfully retrieved conversation detail", res).
		Render(ctx)
}

// SendMessageSync godoc
// @Summary Send a message to a conversation (synchronous)
// @Description Send a message and receive a complete response. Designed for external API consumers.
// @Tags Conversation
// @Accept json
// @Produce json
// @Param id path int64 true "Conversation ID"
// @Param request body entity.SendMessageRequest true "Send message request"
// @Success 200 {object} entity.SendMessageSyncResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/conversation/{id}/message/sync [post]
func (h *Handler) SendMessageSync(ctx fiber.Ctx) error {
	conversationID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(http.StatusBadRequest, "Invalid conversation ID", nil).Render(ctx)
	}

	var reqBody entity.SendMessageRequest
	if err := ctx.Bind().Body(&reqBody); err != nil {
		return response.New(http.StatusBadRequest, "Invalid request body", nil).Render(ctx)
	}

	req := entity.SendMessageRequest{
		ConversationID: conversationID,
		Content:        reqBody.Content,
	}

	res, errs := h.conversationUsecase.SendMessageSync(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "Successfully sent message", res).Render(ctx)
}

// SendMessage godoc
// @Summary Send a message to a conversation (SSE streaming)
// @Description Send a message and receive streaming SSE response with status updates and tokens
// @Tags Conversation
// @Accept json
// @Produce text/event-stream
// @Param id path int64 true "Conversation ID"
// @Param request body entity.SendMessageRequest true "Send message request"
// @Success 200 {string} string "SSE event stream"
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/conversation/{id}/message [post]
func (h *Handler) SendMessage(ctx fiber.Ctx) error {
	conversationID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(http.StatusBadRequest, "Invalid conversation ID", nil).Render(ctx)
	}

	var reqBody entity.SendMessageRequest
	if err := ctx.Bind().Body(&reqBody); err != nil {
		return response.New(http.StatusBadRequest, "Invalid request body", nil).Render(ctx)
	}

	req := entity.SendMessageRequest{
		ConversationID: conversationID,
		Content:        reqBody.Content,
	}

	// Create independent context — Fiber's request context may be cancelled
	// when the handler returns, but SendStreamWriter runs asynchronously.
	streamCtx, cancel := context.WithCancel(context.Background())

	eventCh, errs := h.conversationUsecase.SendMessage(streamCtx, req)
	if errs != nil {
		cancel()
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	ctx.Set("Content-Type", "text/event-stream")
	ctx.Set("Cache-Control", "no-cache")
	ctx.Set("Connection", "keep-alive")

	return ctx.SendStreamWriter(func(w *bufio.Writer) {
		defer cancel()
		defer func() {
			if r := recover(); r != nil {
				// Log panic but can't send to client at this point
				_ = r
			}
		}()

		for event := range eventCh {
			data, _ := json.Marshal(event.Data)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, data)
			if err := w.Flush(); err != nil {
				// Client disconnected
				return
			}
		}
	})
}
