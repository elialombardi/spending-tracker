package telegram

import (
	"context"
	"log"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/gofiber/fiber/v3"
)

const testMessage = "Test notification from Spending Tracker. Your Telegram integration is working."

func RegisterRoutes(app *fiber.App, auth *user.AuthMiddleware, client *Client) {
	var send func(context.Context, string) error
	if client != nil {
		send = client.Send
	}
	registerRoutes(app, auth, send)
}

func registerRoutes(app *fiber.App, auth *user.AuthMiddleware, send func(context.Context, string) error) {
	group := app.Group("/api/telegram", auth.Authenticate, auth.Authorize(user.AdminRole))
	group.Get("/configuration", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		return c.JSON(fiber.Map{"configured": send != nil})
	})
	group.Post("/test", func(c fiber.Ctx) error {
		if send == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "Telegram is not configured on the server."})
		}
		if err := send(c.Context(), testMessage); err != nil {
			log.Printf("Telegram test notification: %v", err)
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Telegram did not confirm delivery. Check the bot token, chat ID, and the bot's access to the chat."})
		}
		return c.SendStatus(fiber.StatusNoContent)
	})
}
