package http

import (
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
// @Router /spaces [get]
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
// @Router /spaces [post]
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
// @Router /spaces/{id} [get]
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
// @Router /spaces/{id}/documents [post]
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
