package migrations

import (
	"database/sql"
	"reflect"
	"testing"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/notes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

func TestMigrateNoteTypesBackfillsFromDirectFolder(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	sqlDB.SetMaxOpenConns(1)
	database, err := gorm.Open(sqlite.New(sqlite.Config{Conn: sqlDB}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`CREATE TABLE note_folders (id integer PRIMARY KEY, parent_id integer, type text NOT NULL DEFAULT 'diary')`,
		`INSERT INTO note_folders VALUES (1, NULL, 'links'), (2, 1, 'tasks_list'), (3, NULL, 'buy_list'), (4, NULL, 'diary')`,
		`CREATE TABLE notes (id integer PRIMARY KEY, folder_id integer, content text)`,
		`INSERT INTO notes VALUES (1, 1, 'keep'), (2, 2, 'keep'), (3, 3, 'keep'), (4, 4, 'keep'), (5, 999, 'keep')`,
	} {
		if err := database.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := database.Migrator().AddColumn(&notes.NoteEntity{}, "Type"); err != nil {
		t.Fatal(err)
	}
	if err := migrateNoteTypes(database); err != nil {
		t.Fatal(err)
	}
	if database.Migrator().HasColumn(&notes.NoteFolderEntity{}, "type") {
		t.Fatal("legacy folder type remains")
	}
	assertTypes := func(want []string) {
		t.Helper()
		var rows []struct{ Type, Content string }
		if err := database.Table("notes").Order("id").Find(&rows).Error; err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, row := range rows {
			got = append(got, row.Type)
			if row.Content != "keep" {
				t.Fatalf("content changed: %+v", row)
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("types = %v, want %v", got, want)
		}
	}
	assertTypes([]string{"links", "tasks_list", "buy_list", "diary", "diary"})
	if err := database.Exec(`UPDATE notes SET folder_id = 2 WHERE id = 1`).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrateNoteTypes(database); err != nil {
		t.Fatal(err)
	}
	assertTypes([]string{"links", "tasks_list", "buy_list", "diary", "diary"})
}
