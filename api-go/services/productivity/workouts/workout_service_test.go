package workouts

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

func workoutTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	conn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	db, err := gorm.Open(sqlite.New(sqlite.Config{Conn: conn}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	return db
}

func TestImportWorkout(t *testing.T) {
	db := workoutTestDB(t)
	if err := db.AutoMigrate(&Session{}, &Timer{}, &Workout{}, &WorkoutSession{}); err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	app.Post("/import", NewWorkoutHandler(NewWorkoutService(db)).ImportWorkout)
	post := func(body string, status int) *WorkoutResponse {
		t.Helper()
		res, err := app.Test(httptest.NewRequest("POST", "/import", strings.NewReader(body)))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != status {
			t.Fatalf("got %d, want %d", res.StatusCode, status)
		}
		var workout WorkoutResponse
		if status == 201 {
			if err := json.NewDecoder(res.Body).Decode(&workout); err != nil {
				t.Fatal(err)
			}
		}
		return &workout
	}
	const body = `{"name":"Intervals","sessions":[
		{"name":"Start","description":"Morning mobility","rounds":3,"cycles":2,"roundPrepareDuration":10,"CycleRestDuration":60,
		"timers":[{"name":"Work","lookupName":" Pushups ","duration":30,"color":"#ef4444","description":"Trainer notes","imageUrl":"https://example.org/demo.png"},{"name":"Rest","duration":15}]},
		{"name":"End","rounds":1,"cycles":1,"timers":[{"name":"Walk","duration":45}]}]}`
	post(strings.Replace(body, `"duration":45`, `"duration":0`, 1), 422)
	post(strings.Replace(body, `"rounds":3`, `"rounds":2500`, 1), 422)
	post(strings.Replace(body, `"Walk"`, `"  "`, 1), 422)
	post(strings.Replace(body, `https://`, `http://`, 1), 422)
	post(strings.Replace(body, `Trainer notes`, strings.Repeat("a", 1001), 1), 422)
	post(strings.Replace(body, `Pushups`, strings.Repeat("a", 101), 1), 422)
	post(strings.Replace(body, `Morning mobility`, strings.Repeat("a", 1001), 1), 422)
	post(strings.Replace(body, `"duration":45`, `"seconds":45`, 1), 400)
	post(body+body, 400)

	if err := db.Exec(`CREATE TRIGGER reject_workout BEFORE INSERT ON workouts BEGIN SELECT RAISE(ABORT, 'failed'); END`).Error; err != nil {
		t.Fatal(err)
	}
	post(body, 500)
	for _, model := range []any{&Session{}, &Timer{}, &Workout{}, &WorkoutSession{}} {
		var count int64
		if err := db.Unscoped().Model(model).Count(&count).Error; err != nil || count != 0 {
			t.Fatalf("failed import left %d %T records: %v", count, model, err)
		}
	}
	if err := db.Exec("DROP TRIGGER reject_workout").Error; err != nil {
		t.Fatal(err)
	}
	w := post(body, 201)
	if w.ID == 0 || w.Name != "Intervals" || len(w.Sessions) != 2 || w.Sessions[1].Name != "End" {
		t.Fatalf("unexpected workout: %+v", w)
	}
	s := w.Sessions[0]
	if s.Name != "Start" || s.Description != "Morning mobility" || s.Rounds != 3 || s.Cycles != 2 || s.RoundPrepareDuration != 10 ||
		s.CycleRestDuration != 60 || len(s.Timers) != 2 || s.Timers[0].Color != "#ef4444" ||
		s.Timers[0].Duration != 30 || s.Timers[1].Name != "Rest" || s.Timers[0].LookupName != "Pushups" ||
		s.Timers[0].Description != "Trainer notes" || s.Timers[0].ImageURL != "https://example.org/demo.png" {
		t.Fatalf("unexpected session: %+v", s)
	}
	service := NewWorkoutService(db)
	_, err := service.UpdateSession(s.ID, &UpdateSessionRequest{Timers: []CreateTimerRequest{
		{Name: "Work", LookupName: "Crunches", Duration: 30, Description: "Revised", ImageURL: "https://example.org/new.png"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	reloaded, err := service.GetWorkoutByID(w.ID)
	if err != nil {
		t.Fatal(err)
	}
	timers := reloaded.Sessions[0].Timers
	if reloaded.Sessions[0].Description != "Morning mobility" {
		t.Fatal("timer edit overwrote the session description")
	}
	if len(timers) != 1 || timers[0].LookupName != "Crunches" || timers[0].Description != "Revised" || timers[0].ImageURL != "https://example.org/new.png" {
		t.Fatalf("updated guide not persisted: %+v", timers)
	}
	for _, description := range []string{"Updated session", ""} {
		if _, err := service.UpdateSession(s.ID, &UpdateSessionRequest{Description: &description}); err != nil {
			t.Fatal(err)
		}
		got, err := service.GetSessionByID(s.ID)
		if err != nil || got.Description != description || got.Timers[0].Description != "Revised" {
			t.Fatalf("session description update: %+v, %v", got, err)
		}
	}
}

func TestLibraryOrderIsAtomicAndIndependentOfWorkoutOrder(t *testing.T) {
	db := workoutTestDB(t)
	if err := db.AutoMigrate(&Session{}, &Timer{}, &Workout{}, &WorkoutSession{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]Session{{Name: "A"}, {Name: "B"}, {Name: "C"}}).Error; err != nil {
		t.Fatal(err)
	}
	service := NewWorkoutService(db)
	workout, err := service.CreateWorkout(&CreateWorkoutRequest{Name: "Repeat", SessionIDs: []uint{2, 1, 2}})
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	app.Put("/order", NewWorkoutHandler(service).ReorderSessions)
	put := func(body string, status int) {
		t.Helper()
		req := httptest.NewRequest("PUT", "/order", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != status {
			t.Fatalf("order %s: got %d, want %d", body, res.StatusCode, status)
		}
	}
	put(`{"sessionIds":[1,3,2]}`, 204)
	put(`{"sessionIds":[2,2,1]}`, 422)
	put(`{"sessionIds":[2,1]}`, 409)
	put(`{"sessionIds":[2,1,99]}`, 409)
	for i, id := range []uint{1, 3, 2} {
		page, err := service.ListSessions(&PaginationQuery{Page: i + 1, Limit: 1})
		if err != nil || len(page.Data) != 1 || page.Data[0].ID != id {
			t.Fatalf("page %d: got %+v, %v, want session %d", i+1, page, err, id)
		}
	}
	saved, err := service.GetWorkoutByID(workout.ID)
	if err != nil || len(saved.Sessions) != 3 || saved.Sessions[0].ID != 2 ||
		saved.Sessions[1].ID != 1 || saved.Sessions[2].ID != 2 {
		t.Fatalf("library order changed playback: %+v, %v", saved, err)
	}
}

func TestListSessionsStopsAfterCountFailure(t *testing.T) {
	db := workoutTestDB(t)
	countErr := errors.New("count unavailable")
	var pageQueried bool
	if err := db.Callback().Query().Before("gorm:query").Register("test:fail_count", func(tx *gorm.DB) {
		if _, isCount := tx.Statement.Dest.(*int64); isCount {
			tx.AddError(countErr)
		} else {
			pageQueried = true
		}
	}); err != nil {
		t.Fatal(err)
	}

	page, err := NewWorkoutService(db).ListSessions(&PaginationQuery{Page: 1, Limit: 10, Search: "interval"})
	if page != nil || !errors.Is(err, countErr) {
		t.Fatalf("ListSessions returned (%+v, %v), want (nil, %v)", page, err, countErr)
	}
	if pageQueried {
		t.Fatal("ListSessions queried the page after the count failed")
	}
}
