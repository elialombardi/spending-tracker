package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/boxing_events"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/diary"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/fuel"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/internal/auth"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/internal/middleware"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/internal/telegram"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/locations"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/marketplace"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/notes"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/reports"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/tasks"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/user"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/workouts"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/youtube"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func registerIdentity(app *fiber.App, database *gorm.DB, users user.UserService, passwordAuth user.AuthService, authenticate *user.AuthMiddleware) (func() error, error) {
	biometricEnabled, err := envBool("BIOMETRIC_AUTH_ENABLED", false)
	if err != nil {
		return nil, err
	}
	if err := users.SeedDefaultUsers(); err != nil {
		return nil, err
	}
	user.NewUserHandler(users, passwordAuth).SetupRoutes(app, authenticate)
	if !biometricEnabled {
		return func() error { return nil }, nil
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	handler, tokens, closeChallenges, err := auth.NewFromEnvironment(database, users, logger)
	if err != nil {
		return nil, err
	}
	handler.RegisterRoutes(app, middleware.JWT(tokens, users))
	return closeChallenges, nil
}

func registerFinance(app *fiber.App, database *gorm.DB, authenticate *user.AuthMiddleware) {
	reports.NewTransactionHandler(reports.NewTransactionService(database)).RegisterRoutes(app, authenticate)
	fuel.NewHandler(fuel.NewService(database)).RegisterRoutes(app, authenticate)
}

func registerProductivity(app *fiber.App, database *gorm.DB, authenticate *user.AuthMiddleware) {
	tasks.NewProjectTaskHandler(tasks.NewProjectTaskService(database)).RegisterRoutes(app, authenticate)
	locations.NewLocationTagHandler(locations.NewLocationService(database)).RegisterRoutes(app, authenticate)
	workouts.NewWorkoutHandler(workouts.NewWorkoutService(database)).RegisterRoutes(app, authenticate)
	notes.NewNotesHandler(notes.NewNotesService(database)).RegisterRoutes(app, authenticate)
	diary.NewHandler(diary.NewService(database)).RegisterRoutes(app, authenticate)
}

func registerIntegrations(app *fiber.App, database *gorm.DB, authenticate *user.AuthMiddleware, ctx context.Context) (func() error, error) {
	development := os.Getenv("APP_ENV") == "development"
	boxingEnabled, err := envBool("BOXING_SYNC_ENABLED", !development)
	if err != nil {
		return nil, err
	}
	youtubeEnabled, err := envBool("YOUTUBE_SYNC_ENABLED", development)
	if err != nil {
		return nil, err
	}
	searchEnabled, err := envBool("SEARCH_SYNC_ENABLED", !development)
	if err != nil {
		return nil, err
	}

	var notifier marketplace.Notifier
	client, err := telegram.New(os.Getenv("TELEGRAM_BOT_TOKEN"), os.Getenv("TELEGRAM_CHAT_ID"))
	if err != nil {
		return nil, err
	}
	if client != nil {
		notifier = client
	}
	var provider marketplace.Provider
	ebay, err := marketplace.NewEbay(os.Getenv("EBAY_CLIENT_ID"), os.Getenv("EBAY_CLIENT_SECRET"))
	if err != nil {
		return nil, err
	}
	if ebay != nil {
		provider = ebay
	}

	boxing := boxing_events.NewService(database, boxing_events.NewPinnacleClient())
	video := youtube.NewService(database, youtube.OAuthConfig{
		ClientID:     os.Getenv("YOUTUBE_CLIENT_ID"),
		ClientSecret: os.Getenv("YOUTUBE_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("YOUTUBE_REDIRECT_URL"),
	})
	market := marketplace.NewService(database, provider, notifier)
	boxing_events.NewHandler(boxing).RegisterRoutes(app, authenticate)
	youtube.NewHandler(video).RegisterRoutes(app, authenticate)
	marketplace.NewHandler(market).RegisterRoutes(app, authenticate, searchEnabled)

	var schedules []<-chan struct{}
	stopYoutubeCancellation := context.AfterFunc(ctx, video.Cancel)
	if boxingEnabled {
		schedules = append(schedules, boxing.StartBackgroundSync(ctx))
	}
	if youtubeEnabled {
		schedules = append(schedules, video.StartBackgroundSync(ctx))
	}
	if searchEnabled {
		schedules = append(schedules, market.StartBackgroundSync(ctx))
	}
	return func() error {
		defer stopYoutubeCancellation()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := video.Shutdown(shutdownCtx)
		for _, done := range schedules {
			select {
			case <-done:
			case <-shutdownCtx.Done():
				return errors.Join(err, fmt.Errorf("wait for background schedulers: %w", shutdownCtx.Err()))
			}
		}
		return err
	}, nil
}
