package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/gorago/internal/handler/http"
)

func InitSpaceRouter(router fiber.Router, h *http.Handler) {
	router.Get("/", h.GetSpaceList)
	router.Post("/", h.CreateNewSpace)
	router.Get("/:id", h.GetSpaceDetail)
	router.Post("/:id/documents", h.UploadSpaceDocument)
}
