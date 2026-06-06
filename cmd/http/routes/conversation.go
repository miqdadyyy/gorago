package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/gorago/internal/handler/http"
)

func InitConversationRouter(router fiber.Router, h *http.Handler) {
	router.Get("/:id", h.GetConversationDetail)
	router.Post("/:id/message", h.SendMessage)
	router.Post("/:id/message/sync", h.SendMessageSync)
}
