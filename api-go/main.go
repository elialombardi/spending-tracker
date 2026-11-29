package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/migrations"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/platform/config"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/platform/postgres"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/finance"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/gateway"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity"
	"github.com/joho/godotenv"

	"github.com/gofiber/fiber/v3"
)

type serviceRole string

const (
	roleMonolith     serviceRole = "monolith"
	roleGateway      serviceRole = "gateway"
	roleMigrate      serviceRole = "migrate"
	roleIdentity     serviceRole = "identity"
	roleFinance      serviceRole = "finance"
	roleProductivity serviceRole = "productivity"
	roleIntegrations serviceRole = "integrations"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (runErr error) {
	role := serviceRole(config.String("APP_SERVICE", string(roleMonolith)))
	switch role {
	case roleMonolith, roleGateway, roleMigrate, roleIdentity, roleFinance, roleProductivity, roleIntegrations:
	default:
		return fmt.Errorf("invalid APP_SERVICE %q", role)
	}
	if role == roleMonolith && os.Getenv("APP_ENV") == "development" {
		log.Println("Loading .env.local file...")
		err := godotenv.Load(".env.local")
		if err != nil {
			return fmt.Errorf("load .env.local: %w", err)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fiberConfig := fiber.Config{}
	if ip := os.Getenv("TRUSTED_GATEWAY_IP"); role == roleIdentity && ip != "" {
		if net.ParseIP(ip) == nil {
			return errors.New("TRUSTED_GATEWAY_IP must be a single IP address")
		}
		fiberConfig.ProxyHeader = fiber.HeaderXForwardedFor
		fiberConfig.TrustProxy = true
		fiberConfig.TrustProxyConfig.Proxies = []string{ip}
		fiberConfig.EnableIPValidation = true
	}
	app := fiber.New(fiberConfig)
	app.Get("/healthz", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })

	if role == roleGateway || role == roleMonolith {
		gateway.RegisterPublic(app)
	}
	if role == roleGateway {
		if err := gateway.RegisterProxy(app); err != nil {
			return err
		}
	} else {
		database, err := postgres.Open()
		if err != nil {
			return err
		}
		sqlDB, err := database.DB()
		if err != nil {
			return err
		}
		defer func() { runErr = errors.Join(runErr, sqlDB.Close()) }()
		if role == roleMigrate || role == roleMonolith {
			if err := migrations.Run(database); err != nil {
				return err
			}
		}
		if role == roleMigrate {
			return nil
		}

		users := user.NewUserService(database)
		passwordAuth := user.NewAuthService(users)
		authenticate := user.NewAuthMiddleware(passwordAuth)
		if role == roleIdentity || role == roleMonolith {
			closeIdentity, err := identity.Register(app, database, users, passwordAuth, authenticate)
			if err != nil {
				return err
			}
			defer func() { runErr = errors.Join(runErr, closeIdentity()) }()
		}
		if role == roleFinance || role == roleMonolith {
			finance.Register(app, database, authenticate)
		}
		if role == roleProductivity || role == roleMonolith {
			productivity.Register(app, database, authenticate)
		}
		if role == roleIntegrations || role == roleMonolith {
			closeIntegrations, err := integrations.Register(app, database, authenticate, ctx)
			if err != nil {
				return err
			}
			defer func() {
				stop()
				runErr = errors.Join(runErr, closeIntegrations())
			}()
		}
	}
	if role == roleGateway || role == roleMonolith {
		gateway.RegisterStatic(app)
	}

	port := config.String("PORT", "7004")
	log.Printf("starting %s on :%s", role, port)
	return app.Listen(":"+port, fiber.ListenConfig{GracefulContext: ctx, ShutdownTimeout: 30 * time.Second})
}
