package tasks

import "github.com/google/uuid"

type ProjectEntity struct {
	// ID          int     `gorm:"column:id;primaryKey;autoIncrement"`
	ID          uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string    `gorm:"column:name;uniqueIndex;not null"`
	Description *string   `gorm:"column:description"`
}

func (ProjectEntity) TableName() string { return "projects" }

type TaskEntity struct {
	ID          uuid.UUID     `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	ProjectID   *uuid.UUID    `gorm:"column:project_id;index:IX_Tasks_ProjectId_TaskDate,priority:1"`
	Name        string        `gorm:"column:name;not null"`
	Cost        float64       `gorm:"column:cost;not null"`
	TaskDate    string        `gorm:"column:task_date;not null;index:IX_Tasks_ProjectId_TaskDate,priority:2"`
	SentOn      *string       `gorm:"column:sent_on"`
	Description *string       `gorm:"column:description"`
	Project     ProjectEntity `gorm:"foreignKey:ProjectID;references:ID;constraint:OnDelete:RESTRICT"`
}

func (TaskEntity) TableName() string { return "tasks" }
