package user

import (
	"github.com/gofiber/fiber/v3"
)

// SetupRoutes configures all routes
func (h *UserHandler) SetupRoutes(app *fiber.App, authMiddleware *AuthMiddleware) {

	// API routes group
	api := app.Group("/api")

	auth := api.Group("/auth")
	{
		auth.Post("/login", h.Login)
	}

	// User routes
	userRoutes := api.Group("/users", authMiddleware.Authenticate, authMiddleware.Authorize(AdminRole))
	{
		userRoutes.Post("/", h.CreateUser)
		userRoutes.Put("/:id", h.UpdateUser)
		userRoutes.Delete("/:id", h.DeleteUser)
		userRoutes.Get("/", h.GetAllUsers)
		userRoutes.Get("/:id", h.GetUser)
		userRoutes.Get("/username/:username", h.GetUserByUsername)

	}
}
