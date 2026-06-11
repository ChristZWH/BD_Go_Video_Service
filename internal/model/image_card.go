package model

import "time"

type ImageCard struct {
	ID        int64      `json:"id"        gorm:"primaryKey;autoIncrement;type:int"`
	Title     string     `json:"title"     gorm:"type:varchar(255);not null"`
	Position  int        `json:"position"  gorm:"column:position;type:int"`
	ImageURLs []ImageURL `json:"imageUrls" gorm:"foreignKey:CardID;constraint:OnDelete:CASCADE"`
	CreatedAt time.Time  `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt time.Time  `json:"updatedAt" gorm:"column:updated_at"`
}

func (ImageCard) TableName() string {
	return "image_cards"
}
