package main

import (
	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/gorago/cmd/http/routes"
)

func InitializeRoutes(app *fiber.App) {
	h := InitHandler()

	routes.InitSpaceRouter(app.Group("/api/space"), h)
	routes.InitConversationRouter(app.Group("/api/conversation"), h)
}
