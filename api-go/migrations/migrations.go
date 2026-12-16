package migrations

import (
	"fmt"
	"log"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/finance/fuel"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/finance/reports"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/mfa"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/passkey"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations/boxing_events"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations/fantacalcio"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations/marketplace"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations/youtube"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/calendar"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/diary"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/locations"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/notes"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/tasks"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/workouts"
	"gorm.io/gorm"
)

func Run(db *gorm.DB) error {
	log.Println("Running AutoMigrate...")
	if err := db.AutoMigrate(
		&user.User{},
		&mfa.State{},
		&passkey.Credential{},
		&passkey.Ceremony{},
		&reports.Transaction{},
		&reports.CategoryRule{},
		&reports.CycleIncomeCategory{},
		&locations.LocationEntity{},
		&locations.TagEntity{},
		&locations.LocationTagEntity{},
		&tasks.ProjectEntity{},
		&tasks.TaskEntity{},
		&notes.NoteFolderEntity{},
		&notes.NoteEntity{},
		&workouts.Session{},
		&workouts.Timer{},
		&workouts.Workout{},
		&workouts.WorkoutSession{},
		&diary.DiaryEntry{},
		&calendar.CalendarEvent{},
		&calendar.CalendarParticipant{},
		&calendar.CalendarLink{},
		&boxing_events.BoxingEvent{},
		&fuel.FuelRecord{},
		&fuel.FuelStats{},
		&youtube.Subscription{},
		&youtube.YoutubeChannel{},
		&youtube.Tag{},
		&youtube.YoutubeVideo{},
		&youtube.ChannelTag{},
		&youtube.SyncLog{},
		&youtube.OAuthToken{},
		&marketplace.Search{},
		&marketplace.Match{},
		&fantacalcio.Tournament{},
		&fantacalcio.Member{},
	); err != nil {
		return fmt.Errorf("migrate PostgreSQL schema: %w", err)
	}
	if err := migrateNoteTypes(db); err != nil {
		return fmt.Errorf("migrate note item types: %w", err)
	}
	log.Println("AutoMigrate completed successfully.")
	return nil
}

func migrateNoteTypes(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if !tx.Migrator().HasColumn(&notes.NoteFolderEntity{}, "type") {
			return tx.Exec(`UPDATE notes SET type = 'diary' WHERE type = ''`).Error
		}
		if err := tx.Exec(`
			UPDATE notes SET type = COALESCE((
				SELECT CASE WHEN note_folders.type IN ('buy_list', 'tasks_list', 'links')
					THEN note_folders.type ELSE 'diary' END
				FROM note_folders WHERE note_folders.id = notes.folder_id
			), 'diary') WHERE notes.type = ''
		`).Error; err != nil {
			return err
		}
		return tx.Exec(`ALTER TABLE note_folders DROP COLUMN type`).Error
	})
}
