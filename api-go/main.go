package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/internal/db"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/user"
	"github.com/joho/godotenv"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	_ "modernc.org/sqlite"
)

type serviceRole string

const (
	monolith     serviceRole = "monolith"
	gateway      serviceRole = "gateway"
	migrator     serviceRole = "migrate"
	identity     serviceRole = "identity"
	finance      serviceRole = "finance"
	productivity serviceRole = "productivity"
	integrations serviceRole = "integrations"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (runErr error) {
	role := serviceRole(getenv("APP_SERVICE", string(monolith)))
	switch role {
	case monolith, gateway, migrator, identity, finance, productivity, integrations:
	default:
		return fmt.Errorf("invalid APP_SERVICE %q", role)
	}
	if role == monolith && os.Getenv("APP_ENV") == "development" {
		log.Println("Loading .env.local file...")
		err := godotenv.Load(".env.local")
		if err != nil {
			return fmt.Errorf("load .env.local: %w", err)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	config := fiber.Config{}
	if ip := os.Getenv("TRUSTED_GATEWAY_IP"); role == identity && ip != "" {
		if net.ParseIP(ip) == nil {
			return errors.New("TRUSTED_GATEWAY_IP must be a single IP address")
		}
		config.ProxyHeader = fiber.HeaderXForwardedFor
		config.TrustProxy = true
		config.TrustProxyConfig.Proxies = []string{ip}
		config.EnableIPValidation = true
	}
	app := fiber.New(config)
	app.Get("/healthz", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })

	if role == gateway || role == monolith {
		app.Use(cors.New())
		app.Get("/api/version", func(c fiber.Ctx) error {
			return c.JSON(fiber.Map{"version": os.Getenv("APP_VERSION")})
		})
	}
	if role == gateway {
		if err := registerGateway(app); err != nil {
			return err
		}
	} else {
		open := db.OpenPostgres
		if role == migrator || role == monolith {
			open = db.NewDatabase
		}
		database, err := open()
		if err != nil {
			return err
		}
		sqlDB, err := database.DB()
		if err != nil {
			return err
		}
		defer func() { runErr = errors.Join(runErr, sqlDB.Close()) }()
		if role == migrator {
			return nil
		}

		users := user.NewUserService(database)
		passwordAuth := user.NewAuthService(users)
		authenticate := user.NewAuthMiddleware(passwordAuth)
		if role == identity || role == monolith {
			closeIdentity, err := registerIdentity(app, database, users, passwordAuth, authenticate)
			if err != nil {
				return err
			}
			defer func() { runErr = errors.Join(runErr, closeIdentity()) }()
		}
		if role == finance || role == monolith {
			registerFinance(app, database, authenticate)
		}
		if role == productivity || role == monolith {
			registerProductivity(app, database, authenticate)
		}
		if role == integrations || role == monolith {
			closeIntegrations, err := registerIntegrations(app, database, authenticate, ctx)
			if err != nil {
				return err
			}
			defer func() {
				stop()
				runErr = errors.Join(runErr, closeIntegrations())
			}()
		}
	}
	if role == gateway || role == monolith {
		configureStaticApp(app)
	}

	port := getenv("PORT", "7004")
	log.Printf("starting %s on :%s", role, port)
	return app.Listen(":"+port, fiber.ListenConfig{GracefulContext: ctx, ShutdownTimeout: 30 * time.Second})
}

func getenv(key, def string) string {
	value := os.Getenv(key)
	if value == "" {
		return def
	}
	return value
}

func envBool(key string, fallback bool) (bool, error) {
	value, present := os.LookupEnv(key)
	if !present {
		return fallback, nil
	}
	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean: %w", key, err)
	}
	return enabled, nil
}
