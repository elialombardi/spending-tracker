package db

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/boxing_events"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/diary"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/fuel"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/marketplace"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/reports"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/user"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/workouts"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/youtube"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDatabase() (*gorm.DB, error) {
	db, err := OpenPostgres()
	if err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		sqlDB, poolErr := db.DB()
		if poolErr != nil {
			return nil, errors.Join(err, poolErr)
		}
		return nil, errors.Join(err, sqlDB.Close())
	}
	return db, nil
}

func OpenPostgres() (*gorm.DB, error) {
	databaseURL := os.Getenv("SPENDING_TRACKER_CONNECTION_STRING")
	if databaseURL == "" && os.Getenv("PGHOST") == "" {
		return nil, fmt.Errorf("set SPENDING_TRACKER_CONNECTION_STRING or PGHOST")
	}

	// Open the connection using GORM and the connection string
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	log.Println("Connected to PostgreSQL successfully!")
	return db, nil
}

func migrate(db *gorm.DB) error {
	log.Println("Running AutoMigrate...")
	if err := db.AutoMigrate(
		&user.User{},
		&reports.Transaction{},
		&reports.CategoryRule{},
		&reports.CycleIncomeCategory{},
		&LocationEntity{},
		&TagEntity{},
		&LocationTagEntity{},
		&ProjectEntity{},
		&TaskEntity{},
		&NoteFolderEntity{},
		&NoteEntity{},
		&workouts.Session{},
		&workouts.Timer{},
		&workouts.Workout{},
		&workouts.WorkoutSession{},
		&diary.DiaryEntry{},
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
	); err != nil {
		return fmt.Errorf("migrate PostgreSQL schema: %w", err)
	}
	log.Println("AutoMigrate completed successfully.")
	return nil
}
