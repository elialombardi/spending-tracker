package locations

type LocationEntity struct {
	ID          int         `gorm:"column:id;primaryKey;autoIncrement"`
	Title       string      `gorm:"column:title;not null"`
	URL         *string     `gorm:"column:url"`
	Lat         float64     `gorm:"column:lat;not null"`
	Lng         float64     `gorm:"column:lng;not null"`
	Description *string     `gorm:"column:description"`
	Tags        []TagEntity `gorm:"many2many:location_tag;joinForeignKey:location_id;joinReferences:tag_id"`
}

func (LocationEntity) TableName() string { return "locations" }

type TagEntity struct {
	ID   int    `gorm:"column:id;primaryKey;autoIncrement"`
	Name string `gorm:"column:name;uniqueIndex;not null"`
}

func (TagEntity) TableName() string { return "tags" }

type LocationTagEntity struct {
	LocationID int `gorm:"column:location_id;primaryKey"`
	TagID      int `gorm:"column:tag_id;primaryKey"`
}

func (LocationTagEntity) TableName() string { return "location_tag" }
