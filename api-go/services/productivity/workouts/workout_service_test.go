package workouts

import (
	"database/sql"
	"errors"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

func TestListSessionsStopsAfterCountFailure(t *testing.T) {
	conn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	db, err := gorm.Open(sqlite.New(sqlite.Config{Conn: conn}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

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
