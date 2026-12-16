package calendar

import (
	"errors"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CalendarEvent struct {
	ID          uint      `json:"id"`
	OwnerID     uint      `json:"-"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartsAt    time.Time `json:"starts_at" gorm:"index"`
	EndsAt      time.Time `json:"ends_at"`
	Version     uint      `json:"version"`
}

// Owners also have a participant row, so visibility and reminders use the same scope.
type CalendarParticipant struct {
	EventID uint `gorm:"primaryKey;autoIncrement:false"`
	UserID  uint `gorm:"primaryKey;autoIncrement:false;index"`
	Minutes *int
	DueAt   *time.Time `gorm:"index"`
}

type eventInput struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Version     uint      `json:"version"`
	SharedWith  *[]string `json:"shared_with"`
	Minutes     *int      `json:"minutes"`
}

type eventView struct {
	CalendarEvent
	Owner      string   `json:"owner" gorm:"-"`
	IsOwner    bool     `json:"is_owner" gorm:"-"`
	SharedWith []string `json:"shared_with" gorm:"-"`
	Minutes    *int     `json:"minutes" gorm:"-"`
}

func respond(c fiber.Ctx, err error) error {
	if err == nil {
		return c.SendStatus(204)
	}
	var e *fiber.Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		e = fiber.NewError(404, "Event not found.")
	} else if !errors.As(err, &e) {
		log.Printf("calendar: %v", err)
		e = fiber.NewError(500, "Calendar request failed.")
	}
	return c.Status(e.Code).JSON(fiber.Map{"message": e.Message})
}

func visible(db *gorm.DB, uid uint) *gorm.DB {
	return db.Model(&CalendarEvent{}).Where("id IN (?)",
		db.Model(&CalendarParticipant{}).Select("event_id").Where("user_id = ?", uid))
}

func Register(app *fiber.App, db *gorm.DB, auth *user.AuthMiddleware) {
	g := app.Group("/api/calendar", auth.Authenticate)
	g.Get("/events", func(c fiber.Ctx) error {
		uid := c.Locals(user.UserIDKey).(uint)
		from, err1 := time.Parse(time.RFC3339, c.Query("from"))
		to, err2 := time.Parse(time.RFC3339, c.Query("to"))
		if err1 != nil || err2 != nil || !from.Before(to) || to.Sub(from) > 45*24*time.Hour {
			return respond(c, fiber.NewError(400, "Invalid calendar range."))
		}
		events := []eventView{}
		err := visible(db, uid).Where("starts_at < ? AND ends_at > ?", to.UTC(), from.UTC()).
			Order("starts_at, id").Find(&events).Error
		if err != nil {
			return respond(c, err)
		}
		if len(events) == 0 {
			return c.JSON(events)
		}
		ids := make([]uint, 0, len(events))
		byID := make(map[uint]*eventView)
		for i := range events {
			e := &events[i]
			e.IsOwner = e.OwnerID == uid
			e.SharedWith = []string{}
			ids = append(ids, e.ID)
			byID[e.ID] = e
		}
		var members []struct {
			CalendarParticipant
			Username string
		}
		err = db.Table("calendar_participants p").Select("p.*, u.username").
			Joins("JOIN users u ON u.id = p.user_id").Where("p.event_id IN ?", ids).
			Order("u.username").Scan(&members).Error
		if err != nil {
			return respond(c, err)
		}
		for _, m := range members {
			e := byID[m.EventID]
			if m.UserID == e.OwnerID {
				e.Owner = m.Username
			} else {
				e.SharedWith = append(e.SharedWith, m.Username)
			}
			if m.UserID == uid {
				e.Minutes = m.Minutes
			}
		}
		return c.JSON(events)
	})

	write := func(c fiber.Ctx) error {
		uid := c.Locals(user.UserIDKey).(uint)
		var input eventInput
		if c.Method() != fiber.MethodDelete {
			if err := c.Bind().Body(&input); err != nil {
				return respond(c, fiber.NewError(400, "Invalid event data."))
			}
			input.Title = strings.TrimSpace(input.Title)
			if input.Title == "" || len(input.Title) > 500 || len(input.Description) > 10000 ||
				input.StartsAt.IsZero() || !input.EndsAt.After(input.StartsAt) ||
				(input.Minutes != nil && (*input.Minutes < 0 || *input.Minutes > 40320)) {
				return respond(c, fiber.NewError(400, "Check the title, dates and reminder (0–40320 minutes)."))
			}
		}
		err := db.Transaction(func(tx *gorm.DB) error {
			event := CalendarEvent{OwnerID: uid}
			if c.Method() != fiber.MethodPost {
				id, err := strconv.ParseUint(c.Params("id"), 10, 63)
				if err != nil || id == 0 {
					return gorm.ErrRecordNotFound
				}
				if err := visible(tx, uid).Clauses(clause.Locking{Strength: "UPDATE"}).First(&event, id).Error; err != nil {
					return err
				}
				// Sharing may have changed while waiting for the event lock.
				if err := tx.Where("event_id = ? AND user_id = ?", id, uid).Take(&CalendarParticipant{}).Error; err != nil {
					return err
				}
				if c.Method() == fiber.MethodDelete {
					q := tx.Where("event_id = ?", id)
					if event.OwnerID != uid {
						if err := tx.Model(&event).Update("version", event.Version+1).Error; err != nil {
							return err
						}
						return q.Where("user_id = ?", uid).Delete(&CalendarParticipant{}).Error
					}
					if err := q.Delete(&CalendarParticipant{}).Error; err != nil {
						return err
					}
					return tx.Delete(&event).Error
				}
				if event.Version != input.Version {
					return fiber.NewError(409, "This event changed. Reopen it to see the latest details.")
				}
			}
			return save(tx, event, uid, input)
		})
		return respond(c, err)
	}
	g.Post("/events", write)
	g.Put("/events/:id", write)
	g.Delete("/events/:id", write)
}

func save(tx *gorm.DB, e CalendarEvent, uid uint, in eventInput) error {
	rescheduled := !e.StartsAt.Equal(in.StartsAt)
	e.Title, e.Description = in.Title, in.Description
	e.StartsAt, e.EndsAt = in.StartsAt.UTC(), in.EndsAt.UTC()
	e.Version++
	if err := tx.Save(&e).Error; err != nil {
		return err
	}
	if in.SharedWith != nil {
		if uid != e.OwnerID {
			return fiber.NewError(403, "Only the owner can change sharing.")
		}
		var ids []uint
		if err := tx.Model(&user.User{}).Where("username IN ? AND disabled = ? AND id <> ?", *in.SharedWith, false, uid).Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) != len(*in.SharedWith) {
			return fiber.NewError(400, "Use unique, active usernames other than your own.")
		}
		ids = append(ids, uid)
		if err := tx.Where("event_id = ? AND user_id NOT IN ?", e.ID, ids).Delete(&CalendarParticipant{}).Error; err != nil {
			return err
		}
		for _, id := range ids {
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&CalendarParticipant{EventID: e.ID, UserID: id}).Error; err != nil {
				return err
			}
		}
	} else if e.Version == 1 {
		if err := tx.Create(&CalendarParticipant{EventID: e.ID, UserID: uid}).Error; err != nil {
			return err
		}
	}
	var participants []CalendarParticipant
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("event_id = ?", e.ID).Find(&participants).Error; err != nil {
		return err
	}
	for _, p := range participants {
		if p.UserID == uid {
			if !rescheduled && (p.Minutes == nil && in.Minutes == nil || p.Minutes != nil && in.Minutes != nil && *p.Minutes == *in.Minutes) {
				continue
			}
			if in.Minutes != nil {
				var count int64
				if err := tx.Model(&CalendarLink{}).Where("user_id = ? AND chat_id IS NOT NULL", uid).Count(&count).Error; err != nil {
					return err
				}
				if count == 0 {
					return fiber.NewError(400, "Link Telegram before enabling reminders.")
				}
			}
			p.Minutes = in.Minutes
		} else if !rescheduled {
			continue
		}
		p.DueAt = nil
		if p.Minutes != nil {
			due := e.StartsAt.Add(-time.Duration(*p.Minutes) * time.Minute)
			p.DueAt = &due
		}
		if err := tx.Save(&p).Error; err != nil {
			return err
		}
	}
	return nil
}
