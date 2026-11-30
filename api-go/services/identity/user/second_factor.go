package user

import (
	"context"
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
)

type SecondFactor interface {
	VerifyPasswordSecondFactor(context.Context, *User, string) error
}

var (
	ErrMFARequired = errors.New("Enter an authenticator or recovery code.")
	ErrMFAInvalid  = errors.New("That code is invalid, expired, or already used.")
	ErrMFARate     = errors.New("Too many code attempts. Try again in a few minutes or use a passkey.")
)

func RespondSecondFactorError(c fiber.Ctx, err error, invalidStatus int) error {
	switch {
	case errors.Is(err, ErrMFARequired):
		return c.Status(invalidStatus).JSON(fiber.Map{"code": "MFA_REQUIRED", "message": err.Error()})
	case errors.Is(err, ErrMFAInvalid):
		return c.Status(invalidStatus).JSON(fiber.Map{"code": "MFA_INVALID", "message": err.Error()})
	case errors.Is(err, ErrMFARate):
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"code": "MFA_RATE_LIMITED", "message": err.Error()})
	default:
		log.Printf("Authenticator verification: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Unable to verify the authenticator code."})
	}
}
