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
	router.Get("/:id/documents/status", h.GetDocumentStatusStream)
	router.Delete("/:id", h.DeleteSpace)
	router.Delete("/:id/documents/:documentId", h.DeleteSpaceDocument)

	router.Get("/:id/conversation", h.GetConversationList)
	router.Post("/:id/conversation", h.CreateNewConversation)
}
