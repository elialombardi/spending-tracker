package user

import (
	"time"

	"gorm.io/gorm"
)

// User represents the user model
type User struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	Username       string         `gorm:"uniqueIndex;size:100;not null" json:"username"`
	Password       string         `gorm:"size:255;not null" json:"-"` // "-" hides from JSON
	Role           string         `gorm:"size:50;default:'Writer'" json:"role"`
	Disabled       bool           `gorm:"not null;default:false" json:"disabled"`
	SessionVersion uint           `gorm:"not null;default:0" json:"-"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName specifies the table name
func (User) TableName() string {
	return "users"
}
