package calendar

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/finance/reports"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/notes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func briefingClock(clock, zone string) (*time.Location, error) {
	if _, err := time.Parse("15:04", clock); err != nil || len(clock) != 5 {
		return nil, errors.New("Use a 24-hour time (HH:MM).")
	}
	loc, err := time.LoadLocation(zone)
	if err != nil || zone == "" || zone == "Local" {
		return nil, errors.New("Choose a valid time zone.")
	}
	return loc, nil
}

// Compare local wall times so the clock change cannot cause a second delivery.
func briefingDue(link CalendarLink, now time.Time) (time.Time, bool) {
	loc, err := briefingClock(link.BriefingTime, link.BriefingZone)
	if err != nil {
		log.Printf("briefing user %d: %v", link.UserID, err)
		return time.Time{}, false
	}
	local := now.In(loc)
	clock, _ := time.Parse("15:04", link.BriefingTime)
	late := (local.Hour()-clock.Hour())*60 + local.Minute() - clock.Minute()
	return local, late >= 0 && late < 60 && link.BriefingSentDate < local.Format(time.DateOnly)
}

func DeliverBriefings(ctx context.Context, db *gorm.DB, now time.Time, send func(context.Context, string, string, bool) error) {
	db = db.WithContext(ctx)
	var links []CalendarLink
	if err := db.Where("chat_id IS NOT NULL AND briefing_time <> ''").Find(&links).Error; err != nil {
		log.Printf("morning briefings: %v", err)
		return
	}
	for _, candidate := range links {
		if ctx.Err() != nil {
			return
		}
		if _, due := briefingDue(candidate, now); !due {
			continue
		}
		err := db.Transaction(func(tx *gorm.DB) error {
			var link CalendarLink
			result := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
				Where("user_id = ? AND chat_id IS NOT NULL AND briefing_time <> ''", candidate.UserID).Find(&link)
			if result.Error != nil || result.RowsAffected == 0 {
				return result.Error
			}
			local, due := briefingDue(link, now)
			if !due {
				return nil
			}
			var account user.User
			result = tx.Select("username", "role").Where("id = ? AND disabled = false", link.UserID).Find(&account)
			if result.Error != nil || result.RowsAffected == 0 {
				return result.Error
			}
			text, err := morningMessage(tx, link, account, local)
			if err != nil {
				return err
			}
			if err := send(ctx, *link.ChatID, text, account.Role == user.AdminRole); err != nil {
				return err
			}
			return tx.Model(&link).Update("briefing_sent_date", local.Format(time.DateOnly)).Error
		})
		if err != nil {
			log.Printf("morning briefing user %d: %v", candidate.UserID, err)
		}
	}
}

func morningMessage(db *gorm.DB, link CalendarLink, account user.User, local time.Time) (string, error) {
	start := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, local.Location())
	today := start.Format(time.DateOnly)
	var events []CalendarEvent
	if err := visible(db, link.UserID).Where("starts_at < ? AND ends_at > ?", start.AddDate(0, 0, 1).UTC(), start.UTC()).
		Order("starts_at, id").Limit(13).Find(&events).Error; err != nil {
		return "", err
	}
	var out strings.Builder
	fmt.Fprintf(&out, "☀️ Good morning, %s!\n%s\n\n📅 Agenda (%s)\n", account.Username, local.Format("Monday, 2 January"), link.BriefingZone)
	if len(events) == 0 {
		out.WriteString("No events today.\n")
	}
	for i, event := range events {
		if i == 12 {
			out.WriteString("More events in Calendar.\n")
			break
		}
		when := event.StartsAt.In(local.Location()).Format("15:04")
		if event.StartsAt.Before(start) {
			when = "Ongoing"
		}
		fmt.Fprintf(&out, "%s - %.100s\n", when, strings.Join(strings.Fields(event.Title), " "))
	}
	var counts struct{ Pending, Overdue, Shopping int }
	if err := db.Model(&notes.NoteEntity{}).Where("completed = false").
		Select(`COUNT(CASE WHEN type = ? THEN 1 END) AS pending,
			COUNT(CASE WHEN type = ? AND end_date < ? THEN 1 END) AS overdue,
			COUNT(CASE WHEN type = ? THEN 1 END) AS shopping`,
			notes.NoteTypeTasksList, notes.NoteTypeTasksList, today, notes.NoteTypeBuyList).Scan(&counts).Error; err != nil {
		return "", err
	}
	fmt.Fprintf(&out, "\n✅ To-dos: %d pending, %d overdue\n🛒 Shopping: %d left\n", counts.Pending, counts.Overdue, counts.Shopping)
	if account.Role == user.AdminRole {
		budget, err := cycleBudget(db, today)
		if err != nil {
			return "", err
		}
		out.WriteString("💰 " + budget + "\n")
	}
	if link.LastWorkoutAt != nil {
		fmt.Fprintf(&out, "💪 Last workout: %s\n", link.LastWorkoutAt.In(local.Location()).Format("2 Jan 2006"))
	}
	phrases := []string{
		"Start with one thing you can finish.",
		"Make room for the work that matters to you.",
		"A little practice today makes tomorrow easier.",
		"Give your next small step your full attention.",
		"Leave space for something that brings you joy.",
		"Ten quiet minutes can move a big idea forward.",
		"Count the progress you usually overlook.",
	}
	out.WriteString("\n💬 " + phrases[local.YearDay()%len(phrases)])
	return out.String(), nil
}

func cycleBudget(db *gorm.DB, today string) (string, error) {
	service := reports.NewTransactionService(db)
	cycles, err := service.FetchCycleOptions()
	if err != nil {
		return "", err
	}
	for _, cycle := range cycles {
		if today < cycle.From || today > cycle.To {
			continue
		}
		report, found, err := service.FetchCycleReport(cycle.From)
		if err != nil {
			return "", err
		}
		if !found {
			break
		}
		end, err := time.Parse(time.DateOnly, report.To)
		if err != nil {
			return "", err
		}
		date, _ := time.Parse(time.DateOnly, today)
		days := end.Sub(date).Hours()/24 + 1
		left := report.TotalIncome - report.TotalSpent
		return fmt.Sprintf("Cycle budget: €%.2f left (€%.2f/day)", left, left/days), nil
	}
	return "Budget: no current cycle.", nil
}
