package productivity

import (
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/calendar"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/diary"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/locations"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/notes"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/tasks"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/workouts"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func Register(app *fiber.App, database *gorm.DB, authenticate *user.AuthMiddleware) {
	calendar.Register(app, database, authenticate)
	tasks.NewProjectTaskHandler(tasks.NewProjectTaskService(database)).RegisterRoutes(app, authenticate)
	locations.NewLocationTagHandler(locations.NewLocationService(database)).RegisterRoutes(app, authenticate)
	workouts.NewWorkoutHandler(workouts.NewWorkoutService(database)).RegisterRoutes(app, authenticate)
	notes.NewNotesHandler(notes.NewNotesService(database)).RegisterRoutes(app, authenticate)
	diary.NewHandler(diary.NewService(database)).RegisterRoutes(app, authenticate)
}
