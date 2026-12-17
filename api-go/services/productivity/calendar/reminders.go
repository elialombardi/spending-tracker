package calendar

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CalendarLink struct {
	UserID           uint    `gorm:"primaryKey;autoIncrement:false"`
	ChatID           *string `gorm:"uniqueIndex"`
	CodeHash         []byte
	ExpiresAt        time.Time
	BriefingTime     string
	BriefingZone     string
	BriefingSentDate string
	LastWorkoutAt    *time.Time
}

func RegisterTelegram(app *fiber.App, db *gorm.DB, auth *user.AuthMiddleware, listener, enabled bool) {
	g := app.Group("/api/calendar-telegram", auth.Authenticate)
	g.Get("/link", func(c fiber.Ctx) error {
		var link CalendarLink
		result := db.Where("user_id = ? AND chat_id IS NOT NULL", c.Locals(user.UserIDKey)).Find(&link)
		if result.Error != nil {
			return respond(c, result.Error)
		}
		return c.JSON(fiber.Map{"linked": result.RowsAffected > 0, "can_link": listener, "enabled": enabled,
			"briefing_time": link.BriefingTime, "briefing_zone": link.BriefingZone})
	})
	g.Put("/briefing", func(c fiber.Ctx) error {
		var input struct {
			Time *string `json:"time"`
			Zone string  `json:"zone"`
		}
		if err := c.Bind().Body(&input); err != nil || input.Time == nil {
			return respond(c, fiber.NewError(400, "Specify a briefing time or an empty string to turn it off."))
		}
		values := map[string]any{"briefing_time": *input.Time, "briefing_zone": input.Zone}
		if *input.Time == "" {
			values["briefing_zone"] = ""
			values["last_workout_at"] = nil
		} else {
			if !enabled {
				return respond(c, fiber.NewError(503, "Telegram delivery is disabled."))
			}
			if _, err := briefingClock(*input.Time, input.Zone); err != nil {
				return respond(c, fiber.NewError(400, err.Error()))
			}
		}
		result := db.Model(&CalendarLink{}).Where("user_id = ? AND chat_id IS NOT NULL", c.Locals(user.UserIDKey)).Updates(values)
		if result.Error == nil && result.RowsAffected == 0 {
			return respond(c, fiber.NewError(409, "Link Telegram first."))
		}
		return respond(c, result.Error)
	})
	g.Post("/workout-completed", func(c fiber.Ctx) error {
		return respond(c, db.Model(&CalendarLink{}).
			Where("user_id = ? AND chat_id IS NOT NULL AND briefing_time <> ''", c.Locals(user.UserIDKey)).
			Update("last_workout_at", time.Now().UTC()).Error)
	})
	g.Post("/link", func(c fiber.Ctx) error {
		if !listener {
			return respond(c, fiber.NewError(503, "Telegram listener is disabled."))
		}
		code := rand.Text()
		hash := sha256.Sum256([]byte(code))
		link := CalendarLink{UserID: c.Locals(user.UserIDKey).(uint), CodeHash: hash[:], ExpiresAt: time.Now().Add(10 * time.Minute)}
		result := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"code_hash", "expires_at"}),
			Where:     clause.Where{Exprs: []clause.Expression{clause.Expr{SQL: "calendar_links.chat_id IS NULL"}}},
		}).Create(&link)
		if result.Error != nil {
			return respond(c, result.Error)
		}
		if result.RowsAffected == 0 {
			return respond(c, fiber.NewError(409, "Already linked."))
		}
		c.Set("Cache-Control", "no-store")
		return c.JSON(fiber.Map{"code": code})
	})
	g.Delete("/link", func(c fiber.Ctx) error {
		uid := c.Locals(user.UserIDKey).(uint)
		return respond(c, db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Where("user_id = ?", uid).Delete(&CalendarLink{}).Error; err != nil {
				return err
			}
			return tx.Model(&CalendarParticipant{}).Where("user_id = ?", uid).Updates(map[string]any{"minutes": nil, "due_at": nil}).Error
		}))
	})
}

func Link(db *gorm.DB, code, chat string) error {
	hash := sha256.Sum256([]byte(code))
	result := db.Model(&CalendarLink{}).Where("code_hash = ? AND expires_at > ? AND chat_id IS NULL", hash[:], time.Now()).
		Updates(map[string]any{"chat_id": chat, "code_hash": nil})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New("invalid or expired calendar code")
	}
	return nil
}

func Deliver(ctx context.Context, db *gorm.DB, send func(context.Context, string, string) error) {
	db = db.WithContext(ctx)
	var due []CalendarParticipant
	if err := db.Where("due_at <= ?", time.Now().UTC()).Order("due_at").Limit(100).Find(&due).Error; err != nil {
		log.Printf("calendar reminders: %v", err)
		return
	}
	for _, item := range due {
		if ctx.Err() != nil {
			return
		}
		err := db.Transaction(func(tx *gorm.DB) error {
			// Recheck under lock so overlapping workers never send the same pending row.
			var p CalendarParticipant
			result := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
				Where("event_id = ? AND user_id = ? AND due_at <= ?", item.EventID, item.UserID, time.Now().UTC()).Find(&p)
			if result.Error != nil || result.RowsAffected == 0 {
				return result.Error
			}
			var target struct {
				Title    string
				StartsAt time.Time
				ChatID   string
			}
			result = tx.Table("calendar_events e").Select("e.title, e.starts_at, l.chat_id").
				Joins("JOIN calendar_links l ON l.user_id = ?", p.UserID).
				Joins("JOIN users u ON u.id = l.user_id AND u.disabled = false AND u.deleted_at IS NULL").
				Where("e.id = ? AND l.chat_id IS NOT NULL", p.EventID).Scan(&target)
			if result.Error != nil {
				return result.Error
			}
			var retry *time.Time
			if result.RowsAffected > 0 && time.Now().Before(target.StartsAt.Add(time.Minute)) {
				message := fmt.Sprintf("Calendar reminder: %s\n%s", target.Title, target.StartsAt.UTC().Format("02 Jan 2006 15:04 MST"))
				if err := send(ctx, target.ChatID, message); err != nil {
					log.Printf("calendar reminder event %d: %v", p.EventID, err)
					next := time.Now().UTC().Add(30 * time.Second)
					retry = &next
				}
			}
			return tx.Model(&p).Update("due_at", retry).Error
		})
		if err != nil {
			log.Printf("calendar reminder: %v", err)
		}
	}
}
