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

// GetSpaceList godoc
// @Summary Get list of spaces
// @Description Get all available spaces
// @Tags Space
// @Accept json
// @Produce json
// @Success 200 {object} entity.GetSpaceListResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/space [get]
func (h *Handler) GetSpaceList(ctx fiber.Ctx) error {
	res, errs := h.spaceUsecase.GetSpaceList(ctx.Context())
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "Successfully retrieved space list", res).Render(ctx)
}

// CreateNewSpace godoc
// @Summary Create a new space
// @Description Create a new space with the provided name and description
// @Tags Space
// @Accept json
// @Produce json
// @Param request body entity.CreateNewSpaceRequest true "Create new space request"
// @Success 200 {object} entity.CreateNewSpaceResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/space [post]
func (h *Handler) CreateNewSpace(ctx fiber.Ctx) error {
	var req entity.CreateNewSpaceRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(http.StatusBadRequest, "Invalid request body", nil).Render(ctx)
	}

	res, errs := h.spaceUsecase.CreateNewSpace(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "Successfully created new space", res).Render(ctx)
}

// GetSpaceDetail godoc
// @Summary Get space detail
// @Description Get details of a specific space by ID
// @Tags Space
// @Accept json
// @Produce json
// @Param id path int64 true "Space ID"
// @Success 200 {object} entity.GetSpaceDetailResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/space/{id} [get]
func (h *Handler) GetSpaceDetail(ctx fiber.Ctx) error {
	spaceID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(http.StatusBadRequest, "Invalid space ID", nil).Render(ctx)
	}

	req := entity.GetSpaceDetailRequest{
		ID: spaceID,
	}

	res, errs := h.spaceUsecase.GetSpaceDetail(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "Successfully retrieved space detail", res).Render(ctx)
}

// UploadSpaceDocument godoc
// @Summary Upload documents to a space
// @Description Upload one or more documents to a specific space
// @Tags Space
// @Accept multipart/form-data
// @Produce json
// @Param id path int64 true "Space ID"
// @Param files formData file true "Documents to upload" collectionFormat:"multi"
// @Success 200 {object} entity.UploadSpaceDocumentResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/space/{id}/documents [post]
func (h *Handler) UploadSpaceDocument(ctx fiber.Ctx) error {
	spaceID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(http.StatusBadRequest, "Invalid space ID", nil).Render(ctx)
	}

	form, err := ctx.MultipartForm()
	if err != nil {
		return response.New(http.StatusBadRequest, "Failed to parse multipart form", nil).
			Render(ctx)
	}

	files := form.File["files"]
	if len(files) == 0 {
		return response.New(http.StatusBadRequest, "No files uploaded", nil).Render(ctx)
	}

	req := entity.UploadSpaceDocumentRequest{
		SpaceID: spaceID,
		Files:   files,
	}

	res, errs := h.spaceUsecase.UploadSpaceDocument(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "Successfully uploaded documents", res).Render(ctx)
}

// DeleteSpace godoc
// @Summary Delete a space
// @Description Delete a specific space and all its documents by ID
// @Tags Space
// @Accept json
// @Produce json
// @Param id path int64 true "Space ID"
// @Success 200 {object} entity.DeleteSpaceResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/space/{id} [delete]
func (h *Handler) DeleteSpace(ctx fiber.Ctx) error {
	spaceID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(http.StatusBadRequest, "Invalid space ID", nil).Render(ctx)
	}

	req := entity.DeleteSpaceRequest{
		ID: spaceID,
	}

	res, errs := h.spaceUsecase.DeleteSpace(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "Successfully deleted space", res).Render(ctx)
}

// DeleteSpaceDocument godoc
// @Summary Delete a space document
// @Description Delete a specific document from a space
// @Tags Space
// @Accept json
// @Produce json
// @Param id path int64 true "Space ID"
// @Param documentId path int64 true "Document ID"
// @Success 200 {object} entity.DeleteSpaceDocumentResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/space/{id}/documents/{documentId} [delete]
func (h *Handler) DeleteSpaceDocument(ctx fiber.Ctx) error {
	spaceID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(http.StatusBadRequest, "Invalid space ID", nil).Render(ctx)
	}

	documentID, err := strconv.ParseInt(ctx.Params("documentId"), 10, 64)
	if err != nil {
		return response.New(http.StatusBadRequest, "Invalid document ID", nil).Render(ctx)
	}

	req := entity.DeleteSpaceDocumentRequest{
		SpaceID:    spaceID,
		DocumentID: documentID,
	}

	res, errs := h.spaceUsecase.DeleteSpaceDocument(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "Successfully deleted document", res).Render(ctx)
}

// GetDocumentStatusStream godoc
// @Summary Stream document ingestion status updates (SSE)
// @Description Stream real-time document ingestion status updates for a space via SSE
// @Tags Space
// @Produce text/event-stream
// @Param id path int64 true "Space ID"
// @Success 200 {string} string "SSE event stream"
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/space/{id}/documents/status [get]
func (h *Handler) GetDocumentStatusStream(ctx fiber.Ctx) error {
	spaceID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(http.StatusBadRequest, "Invalid space ID", nil).Render(ctx)
	}

	req := entity.GetDocumentStatusStreamRequest{
		SpaceID: spaceID,
	}

	streamCtx, cancel := context.WithCancel(context.Background())

	eventCh, errs := h.spaceUsecase.GetDocumentStatusStream(streamCtx, req)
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
				_ = r
			}
		}()

		for event := range eventCh {
			data, _ := json.Marshal(event.Data)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, data)
			if err := w.Flush(); err != nil {
				return
			}
		}
	})
}
