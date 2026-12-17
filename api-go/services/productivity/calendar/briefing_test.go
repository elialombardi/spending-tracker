package calendar

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/finance/reports"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/notes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestMorningDelivery(t *testing.T) {
	conn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	db, err := gorm.Open(sqlite.New(sqlite.Config{Conn: conn}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&user.User{}, &CalendarEvent{}, &CalendarParticipant{}, &CalendarLink{},
		&notes.NoteEntity{}, &reports.Transaction{}, &reports.CycleIncomeCategory{}); err != nil {
		t.Fatal(err)
	}
	create := func(value any) {
		t.Helper()
		if err := db.Create(value).Error; err != nil {
			t.Fatal(err)
		}
	}
	now := time.Date(2026, 3, 29, 6, 30, 0, 0, time.UTC) // 08:30 after Rome switches to summer time.
	previous := now.Add(-24 * time.Hour)
	chat, disabled := "111", "222"
	create(&[]user.User{{Username: "alice"}, {Username: "bob", Disabled: true}})
	create(&[]CalendarLink{
		{UserID: 1, ChatID: &chat, BriefingTime: "08:30", BriefingZone: "Europe/Rome", LastWorkoutAt: &previous},
		{UserID: 2, ChatID: &disabled, BriefingTime: "08:30", BriefingZone: "Europe/Rome"},
	})
	create(&[]CalendarEvent{
		{Title: "Shared", StartsAt: now, EndsAt: now.Add(time.Hour)},
		{Title: "Private", StartsAt: now, EndsAt: now.Add(time.Hour)},
		{Title: "Tomorrow", StartsAt: now.Add(16 * time.Hour), EndsAt: now.Add(17 * time.Hour)},
	})
	create(&[]CalendarParticipant{{EventID: 1, UserID: 1}, {EventID: 2, UserID: 2}, {EventID: 3, UserID: 1}})
	due := "2026-03-28"
	create(&[]notes.NoteEntity{
		{Type: notes.NoteTypeTasksList, EndDate: &due}, {Type: notes.NoteTypeTasksList},
		{Type: notes.NoteTypeTasksList, EndDate: &due, Completed: true}, {Type: notes.NoteTypeBuyList},
	})
	create(&[]reports.Transaction{
		{ID: "income", BookingDate: "2026-03-01", Amount: 100},
		{ID: "payment", BookingDate: "2026-03-28", Amount: -40},
		{ID: "excluded", BookingDate: "2026-03-28", Amount: -30, ExcludeFromCalculations: true},
	})
	var attempts int
	send := func(_ context.Context, recipient, text string, admin bool) error {
		attempts++
		if recipient != chat || strings.Contains(text, "Private") || strings.Contains(text, "Tomorrow") != (attempts == 3) {
			t.Fatalf("wrong recipient or agenda: %s %s", recipient, text)
		}
		if attempts == 1 {
			return errors.New("temporary failure")
		}
		if attempts == 2 {
			for _, want := range []string{"alice", "08:30 - Shared", "2 pending, 1 overdue", "Shopping: 1", "Last workout: 28 Mar"} {
				if !strings.Contains(text, want) {
					t.Fatalf("missing %q: %s", want, text)
				}
			}
			if admin || strings.Contains(text, "€") {
				t.Fatal("non-admin received budget")
			}
		} else if !admin || !strings.Contains(text, "€60.00 left (€30.00/day)") {
			t.Fatal(text)
		}
		return nil
	}
	for _, offset := range []time.Duration{-time.Minute, 0, time.Minute, 2 * time.Minute} {
		DeliverBriefings(t.Context(), db, now.Add(offset), send)
	}
	if attempts != 2 {
		t.Fatalf("expected one failure and one success, got %d attempts", attempts)
	}
	if err := db.Model(&user.User{}).Where("id = 1").Update("role", user.AdminRole).Error; err != nil {
		t.Fatal(err)
	}
	DeliverBriefings(t.Context(), db, now.Add(24*time.Hour), send)
	DeliverBriefings(t.Context(), db, now.Add(49*time.Hour), send)
	if attempts != 3 {
		t.Fatalf("expected only the next scheduled briefing, got %d attempts", attempts)
	}
}
