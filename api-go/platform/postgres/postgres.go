package postgres

import (
	"fmt"
	"log"
	"os"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Open() (*gorm.DB, error) {
	databaseURL := os.Getenv("SPENDING_TRACKER_CONNECTION_STRING")
	if databaseURL == "" && os.Getenv("PGHOST") == "" {
		return nil, fmt.Errorf("set SPENDING_TRACKER_CONNECTION_STRING or PGHOST")
	}
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}
	log.Println("Connected to PostgreSQL successfully!")
	return db, nil
}

func IsUniqueConstraint(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	return strings.Contains(message, "UNIQUE constraint failed") || strings.Contains(message, "UNIQUE constraint violation")
}
