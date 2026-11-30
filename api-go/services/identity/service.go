package identity

import (
	"log/slog"
	"os"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/platform/config"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/biometric"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/mfa"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/passkey"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func Register(app *fiber.App, database *gorm.DB, users user.UserService, passwordAuth user.AuthService, authenticate *user.AuthMiddleware) (func() error, error) {
	biometricEnabled, err := config.Bool("BIOMETRIC_AUTH_ENABLED", false)
	if err != nil {
		return nil, err
	}
	if err := users.SeedDefaultUsers(); err != nil {
		return nil, err
	}
	factors, err := mfa.FromEnvironment(database)
	if err != nil {
		return nil, err
	}
	user.NewUserHandler(users, passwordAuth).WithSecondFactor(factors).SetupRoutes(app, authenticate)
	factors.RegisterRoutes(app, users, authenticate)
	if err := passkey.Register(app, database, users, passwordAuth, authenticate, os.Getenv("PASSKEY_ORIGIN"), factors); err != nil {
		return nil, err
	}
	if !biometricEnabled {
		return func() error { return nil }, nil
	}
	return RegisterBiometric(app, database, users, slog.New(slog.NewJSONHandler(os.Stdout, nil)))
}

func RegisterBiometric(app *fiber.App, database *gorm.DB, users user.UserService, logger *slog.Logger) (func() error, error) {
	handler, tokens, closeChallenges, err := biometric.NewFromEnvironment(database, users, logger)
	if err != nil {
		return nil, err
	}
	handler.RegisterRoutes(app, biometric.RequirePasswordToken(tokens, users))
	return closeChallenges, nil
}
