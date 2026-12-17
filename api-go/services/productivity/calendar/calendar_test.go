package calendar

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

type testAuth struct{ user.AuthService }

func (testAuth) ValidateToken(name string) (*user.User, error) {
	return &user.User{ID: map[string]uint{"alice": 1, "bob": 2, "eve": 3}[name]}, nil
}

func TestSharedCalendar(t *testing.T) {
	conn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	db, err := gorm.Open(sqlite.New(sqlite.Config{Conn: conn}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&user.User{}, &CalendarEvent{}, &CalendarParticipant{}, &CalendarLink{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]user.User{{Username: "alice"}, {Username: "bob"}, {Username: "eve"}}).Error; err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	auth := user.NewAuthMiddleware(testAuth{})
	Register(app, db, auth)
	RegisterTelegram(app, db, auth, true, true)
	call := func(name, method, path, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+name)
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status {
			t.Fatalf("%s %s: %d %s %v", name, path, res.StatusCode, data, err)
		}
		return string(data)
	}
	for name, chat := range map[string]string{"alice": "111", "bob": "222"} {
		var response struct{ Code string }
		if err := json.Unmarshal([]byte(call(name, "POST", "calendar-telegram/link", "", 200)), &response); err != nil {
			t.Fatal(err)
		}
		if err := Link(db, response.Code, chat); err != nil {
			t.Fatal(err)
		}
		if Link(db, response.Code, "333") == nil {
			t.Fatal("reused link code")
		}
	}
	const briefing = "calendar-telegram/briefing"
	const schedule = `{"time":"08:30","zone":"Europe/Rome"}`
	call("eve", "PUT", briefing, schedule, 409)
	call("alice", "PUT", briefing, `{"time":"25:00","zone":"UTC"}`, 400)
	call("alice", "PUT", briefing, `{"time":"08:30","zone":"Unknown"}`, 400)
	call("alice", "PUT", briefing, schedule, 204)
	if got := call("alice", "GET", "calendar-telegram/link", "", 200); !strings.Contains(got, `"briefing_time":"08:30"`) {
		t.Fatal(got)
	}
	call("alice", "POST", "calendar-telegram/workout-completed", "", 204)
	var link CalendarLink
	if err := db.First(&link, 1).Error; err != nil || link.LastWorkoutAt == nil {
		t.Fatalf("missing completion: %v", err)
	}
	call("alice", "PUT", briefing, `{"time":""}`, 204)
	var cleared CalendarLink
	if err := db.First(&cleared, 1).Error; err != nil || cleared.LastWorkoutAt != nil || cleared.BriefingTime != "" {
		t.Fatalf("briefing not cleared: %v", err)
	}
	const events = "calendar/events"
	now := time.Now().UTC().Truncate(time.Second)
	start := now.Add(5 * time.Minute).Format(time.RFC3339)
	end := now.Add(time.Hour).Format(time.RFC3339)
	body := fmt.Sprintf(`{"title":"Lunch","starts_at":"%s","ends_at":"%s","minutes":10,"shared_with":["bob"]}`, start, end)
	call("alice", "POST", events, body, 204)
	list := events + "?from=" + now.Format(time.RFC3339) + "&to=" + end
	if got := call("eve", "GET", list, "", 200); got != "[]" {
		t.Fatal(got)
	}
	call("eve", "DELETE", events+"/1", "", 404)
	call("eve", "PUT", events+"/1", body, 404)
	if got := call("bob", "GET", list, "", 200); !strings.Contains(got, `"minutes":null`) || !strings.Contains(got, `"owner":"alice"`) {
		t.Fatal(got)
	}
	call("bob", "PUT", events+"/1", strings.Replace(body, `"minutes":10`, `"version":1`, 1), 403)
	edit := fmt.Sprintf(`{"title":"Brunch","starts_at":"%s","ends_at":"%s","version":1,"minutes":1}`, start, end)
	call("bob", "PUT", events+"/1", edit, 204)
	if got := call("alice", "GET", list, "", 200); !strings.Contains(got, `"minutes":10`) || !strings.Contains(got, `"title":"Brunch"`) {
		t.Fatal(got)
	}
	var sent []string
	send := func(_ context.Context, chat, text string) error {
		sent = append(sent, chat)
		if !strings.Contains(text, "Brunch") {
			t.Error(text)
		}
		return nil
	}
	Deliver(t.Context(), db, send)
	Deliver(t.Context(), db, send)
	if fmt.Sprint(sent) != "[111]" {
		t.Fatal(sent)
	}
	call("bob", "DELETE", events+"/1", "", 204)
	if got := call("bob", "GET", list, "", 200); got != "[]" {
		t.Fatal(got)
	}
	call("alice", "DELETE", events+"/1", "", 204)
	if got := call("alice", "GET", list, "", 200); got != "[]" {
		t.Fatal(got)
	}
}
