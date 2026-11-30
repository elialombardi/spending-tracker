// Command api runs the authentication-only API. The root command runs the full application.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/migrations"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/platform/config"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/platform/postgres"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/mfa"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/gofiber/fiber/v3"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("authentication API stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) (runErr error) {
	database, err := postgres.Open()
	if err != nil {
		return err
	}
	sqlDB, err := database.DB()
	if err != nil {
		return err
	}
	defer func() { runErr = errors.Join(runErr, sqlDB.Close()) }()
	if err := migrations.Run(database); err != nil {
		return err
	}
	users := user.NewUserService(database)
	app := fiber.New(fiber.Config{BodyLimit: 8192})
	passwordAuth := user.NewAuthService(users)
	factors, err := mfa.FromEnvironment(database)
	if err != nil {
		return err
	}
	app.Post("/api/auth/login", user.NewUserHandler(users, passwordAuth).WithSecondFactor(factors).Login)
	closeChallenges, err := identity.RegisterBiometric(app, database, users, logger)
	if err != nil {
		return err
	}
	defer func() { runErr = errors.Join(runErr, closeChallenges()) }()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	port := config.String("PORT", "7004")
	return app.Listen(":"+port, fiber.ListenConfig{GracefulContext: ctx, ShutdownTimeout: 30 * time.Second})
}
