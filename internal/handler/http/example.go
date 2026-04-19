package http

import (
	"net/http"

	"github.com/gofiber/fiber/v3"

	"github.com/Aincrads/go-project-template/internal/pkg/response"
)

func (h *Handler) HandleExample(ctx fiber.Ctx) error {
	h.exampleUsecase.TestExample(ctx.Context())
	data := map[string]string{
		"message": "hello world",
	}
	return response.New(http.StatusOK, "OK BANG", data).Render(ctx)
}

func (h *Handler) HandleExampleSuccess(ctx fiber.Ctx) error {
	data, err := h.exampleUsecase.TestHttpSuccess(ctx.Context())
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "OK BANG", data).Render(ctx)
}

func (h *Handler) HandleExampleBadRequest(ctx fiber.Ctx) error {
	err := h.exampleUsecase.TestHttpBadRequest(ctx.Context())
	return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
}
