package model

import "time"

// RecommendKeyword — AI-generated recommendation keywords for videos
type RecommendKeyword struct {
	ID        int64     `json:"id"       gorm:"primaryKey;autoIncrement;type:int"`
	Keyword   string    `json:"keyword"  gorm:"type:varchar(100);not null"`
	VideoID   *int64    `json:"videoId"  gorm:"column:video_id;type:int;index"` // nullable — NULL means global keyword
	Source    string    `json:"source"   gorm:"type:varchar(20);not null;default:manual"`
	Score     float64   `json:"score"    gorm:"column:score;type:decimal(3,2)"`
	CreatedAt time.Time `json:"createdAt" gorm:"column:created_at"`
}

func (RecommendKeyword) TableName() string {
	return "recommend_keywords"
}
