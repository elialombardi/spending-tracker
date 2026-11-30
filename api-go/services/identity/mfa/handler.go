package mfa

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image/png"
	"strings"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

func (s *Service) RegisterRoutes(app *fiber.App, users user.UserService, auth *user.AuthMiddleware) {
	group := app.Group("/api/auth/mfa", auth.Authenticate, func(c fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		return c.Next()
	})
	setupLimit := limiter.New(limiter.Config{Max: 20, KeyGenerator: func(c fiber.Ctx) string {
		name, _ := c.Locals(user.UsernameKey).(string)
		return name
	}})
	group.Get("/", func(c fiber.Ctx) error {
		id, _ := c.Locals(user.UserIDKey).(uint)
		var state State
		err := s.db.WithContext(c.Context()).Where("user_id = ?", id).Find(&state).Error
		if err != nil {
			return managementError(c, err)
		}
		return c.JSON(fiber.Map{
			"configured": s.vault != nil, "enabled": len(state.Secret) != 0, "recoveryCodesRemaining": len(state.Recovery),
		})
	})
	group.Post("/setup", setupLimit, func(c fiber.Ctx) error {
		account, _, err := confirmPassword(c, users)
		if err != nil {
			return managementError(c, err)
		}
		key, err := s.begin(c.Context(), account)
		if err != nil {
			return managementError(c, err)
		}
		image, err := key.Image(256, 256)
		if err != nil {
			return managementError(c, err)
		}
		var buffer bytes.Buffer
		if err := png.Encode(&buffer, image); err != nil {
			return managementError(c, err)
		}
		return c.JSON(fiber.Map{"secret": key.Secret(), "qr": base64.StdEncoding.EncodeToString(buffer.Bytes())})
	})
	group.Post("/confirm", func(c fiber.Ctx) error {
		var input struct{ Code string }
		if err := c.Bind().JSON(&input); err != nil || len(input.Code) > 64 {
			return managementError(c, fiber.ErrBadRequest)
		}
		account, err := sessionAccount(c, users)
		if err != nil {
			return managementError(c, err)
		}
		codes, err := s.confirm(c.Context(), account, strings.TrimSpace(input.Code))
		if err != nil {
			return managementError(c, err)
		}
		return c.JSON(fiber.Map{"recoveryCodes": codes})
	})
	group.Post("/disable", setupLimit, func(c fiber.Ctx) error {
		account, code, err := confirmPassword(c, users)
		if err == nil {
			err = s.verify(c.Context(), account, code, true)
		}
		if err != nil {
			return managementError(c, err)
		}
		return c.SendStatus(fiber.StatusNoContent)
	})
}

func sessionAccount(c fiber.Ctx, users user.UserService) (*user.User, error) {
	id, _ := c.Locals(user.UserIDKey).(uint)
	response, err := users.GetByID(id)
	if err != nil {
		return nil, err
	}
	return &user.User{ID: id, Username: response.Username, SessionVersion: response.SessionVersion}, nil
}

func confirmPassword(c fiber.Ctx, users user.UserService) (*user.User, string, error) {
	var input struct{ Password, Code string }
	if err := c.Bind().JSON(&input); err != nil || input.Password == "" || len(input.Code) > 64 {
		return nil, "", fiber.ErrBadRequest
	}
	name, _ := c.Locals(user.UsernameKey).(string)
	id, _ := c.Locals(user.UserIDKey).(uint)
	account, err := users.Authenticate(name, input.Password)
	if err != nil || account.ID != id {
		return nil, "", fiber.NewError(fiber.StatusForbidden, "Password confirmation failed.")
	}
	return account, input.Code, nil
}

func managementError(c fiber.Ctx, err error) error {
	var input *fiber.Error
	switch {
	case errors.As(err, &input):
		return c.Status(input.Code).JSON(fiber.Map{"message": input.Message})
	case errors.Is(err, errAlreadyEnabled), errors.Is(err, errNoSetup), errors.Is(err, errNotEnabled), errors.Is(err, errAccountChanged):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"message": err.Error()})
	case errors.Is(err, errNotConfigured):
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"message": err.Error()})
	default:
		return user.RespondSecondFactorError(c, err, fiber.StatusBadRequest)
	}
}
