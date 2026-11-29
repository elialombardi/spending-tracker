package notes

import "time"

type NoteFolderEntity struct {
	ID       uint              `gorm:"column:id;primaryKey;autoIncrement"`
	Name     string            `gorm:"column:name;not null"`
	Position int               `gorm:"column:position;not null;default:0"`
	ParentID *uint             `gorm:"column:parent_id;index"`
	Parent   *NoteFolderEntity `gorm:"foreignKey:ParentID;references:ID;constraint:OnDelete:CASCADE"`
}

func (NoteFolderEntity) TableName() string { return "note_folders" }

type NoteEntity struct {
	ID          uint      `gorm:"column:id;primaryKey;autoIncrement"`
	FolderID    uint      `gorm:"column:folder_id;not null;index"`
	Type        string    `gorm:"column:type;not null;default:''"`
	Position    int       `gorm:"column:position;not null;default:0"`
	Title       string    `gorm:"column:title;not null"`
	Content     string    `gorm:"column:content;type:text;not null"`
	URL         *string   `gorm:"column:url;type:text"`
	Description *string   `gorm:"column:description;type:text"`
	EndDate     *string   `gorm:"column:end_date"`
	Completed   bool      `gorm:"column:completed;not null;default:false"`
	StyleJSON   string    `gorm:"column:style_json;type:text;not null;default:'{}'"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (NoteEntity) TableName() string { return "notes" }
