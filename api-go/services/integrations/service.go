package integrations

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/platform/config"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations/boxing_events"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations/fantacalcio"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations/jobs"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations/marketplace"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations/telegram"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations/youtube"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/calendar"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/notes"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func Register(app *fiber.App, database *gorm.DB, authenticate *user.AuthMiddleware, ctx context.Context) (func() error, error) {
	development := os.Getenv("APP_ENV") == "development"
	boxingEnabled, err := config.Bool("BOXING_SYNC_ENABLED", !development)
	if err != nil {
		return nil, err
	}
	youtubeEnabled, err := config.Bool("YOUTUBE_SYNC_ENABLED", development)
	if err != nil {
		return nil, err
	}
	searchEnabled, err := config.Bool("SEARCH_SYNC_ENABLED", !development)
	if err != nil {
		return nil, err
	}

	var notifier marketplace.Notifier
	listenerEnabled, err := config.Bool("TELEGRAM_LISTENER_ENABLED", false)
	if err != nil {
		return nil, err
	}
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
	fantasy := fantacalcio.NewService(database, os.Getenv("FANTACALCIO_API_FOOTBALL_KEY"))
	boxing_events.NewHandler(boxing).RegisterRoutes(app, authenticate)
	youtube.NewHandler(video).RegisterRoutes(app, authenticate)
	marketplace.NewHandler(market).RegisterRoutes(app, authenticate, searchEnabled)
	telegram.RegisterRoutes(app, authenticate, client)
	fantasy.RegisterRoutes(app, authenticate)

	var schedules []<-chan struct{}
	calendar.RegisterTelegram(app, database, authenticate, listenerEnabled, client != nil)
	if listenerEnabled {
		done, err := client.StartListener(ctx, func(ctx context.Context, path string, req notes.CreateNoteRequest) (*notes.NoteResponse, error) {
			return notes.CreateNoteAtPath(database.WithContext(ctx), path, req)
		}, func(ctx context.Context, code, chat string) error {
			return calendar.Link(database.WithContext(ctx), code, chat)
		})
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, done)
	}
	if client != nil {
		schedules = append(schedules, jobs.Start(ctx, 15*time.Second, func(ctx context.Context) {
			calendar.Deliver(ctx, database, client.SendTo)
		}))
		schedules = append(schedules, jobs.Start(ctx, time.Minute, func(ctx context.Context) {
			calendar.DeliverBriefings(ctx, database, time.Now(), client.SendBriefing)
		}))
	}
	schedules = append(schedules, fantasy.StartBackgroundSync(ctx))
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
