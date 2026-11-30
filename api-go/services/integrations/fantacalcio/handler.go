package fantacalcio

import (
	"errors"
	"log"
	"strconv"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func (s *Service) RegisterRoutes(app *fiber.App, auth *user.AuthMiddleware) {
	group := app.Group("/api/fantacalcio", auth.Authenticate)
	group.Get("/", withAccount(func(c fiber.Ctx, userID uint) error {
		list, err := s.list(c.Context(), userID)
		if err != nil {
			return err
		}
		return c.JSON(list)
	}))
	group.Post("/", withAccount(func(c fiber.Ctx, userID uint) error {
		var in createInput
		if err := c.Bind().JSON(&in); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid tournament JSON")
		}
		id, err := s.create(c.Context(), userID, in)
		if err != nil {
			return err
		}
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id})
	}))
	group.Post("/join", withAccount(func(c fiber.Ctx, userID uint) error {
		var in struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}
		if err := c.Bind().JSON(&in); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid invite JSON")
		}
		id, err := s.join(c.Context(), userID, in.Code, in.Name)
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{"id": id})
	}))
	group.Get("/:id", withTournament(func(c fiber.Ctx, userID, id uint) error {
		t, err := s.get(c.Context(), userID, id)
		if err != nil {
			return err
		}
		return c.JSON(t)
	}))
	group.Post("/:id/actions", withTournament(func(c fiber.Ctx, userID, id uint) error {
		var in action
		if err := c.Bind().JSON(&in); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid tournament action JSON")
		}
		if err := s.update(c.Context(), userID, id, in); err != nil {
			return err
		}
		return c.SendStatus(fiber.StatusNoContent)
	}))
}

func withTournament(handle func(fiber.Ctx, uint, uint) error) fiber.Handler {
	return withAccount(func(c fiber.Ctx, userID uint) error {
		id, err := strconv.ParseUint(c.Params("id"), 10, 32)
		if err != nil || id == 0 {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid tournament ID")
		}
		return handle(c, userID, uint(id))
	})
}

func withAccount(handle func(fiber.Ctx, uint) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, ok := c.Locals(user.UserIDKey).(uint)
		if !ok || id == 0 {
			return fiber.ErrUnauthorized
		}
		c.Set(fiber.HeaderCacheControl, "no-store")
		err := handle(c, id)
		if err == nil {
			return nil
		}
		var rule ruleError
		var badRequest *fiber.Error
		switch {
		case errors.As(err, &rule):
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": rule.Error()})
		case errors.Is(err, errOrganizer):
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
		case errors.Is(err, gorm.ErrRecordNotFound):
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Tournament or invite not found"})
		case errors.As(err, &badRequest):
			return c.Status(badRequest.Code).JSON(fiber.Map{"error": badRequest.Message})
		default:
			log.Printf("Fantacalcio API: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Unable to access the tournament"})
		}
	}
}
