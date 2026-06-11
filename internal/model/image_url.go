package model

type ImageURL struct {
	ID        int64  `json:"-"          gorm:"primaryKey;autoIncrement;type:int"`
	CardID    int64  `json:"cardId"     gorm:"column:card_id;type:int;not null;index"`
	URL       string `json:"url"        gorm:"type:varchar(500);not null"`
	SortOrder int    `json:"sortOrder"  gorm:"column:sort_order;type:int"`
}

func (ImageURL) TableName() string {
	return "image_urls"
}
