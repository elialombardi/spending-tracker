package finance

import (
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/finance/fuel"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/finance/reports"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func Register(app *fiber.App, database *gorm.DB, authenticate *user.AuthMiddleware) {
	reports.NewTransactionHandler(reports.NewTransactionService(database)).RegisterRoutes(app, authenticate)
	fuel.NewHandler(fuel.NewService(database)).RegisterRoutes(app, authenticate)
}
