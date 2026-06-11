package dao

import (
	"go-video-server/internal/model"

	"gorm.io/gorm"
)

type KeywordDAO struct {
	db *gorm.DB
}

func NewKeywordDAO(db *gorm.DB) *KeywordDAO {
	return &KeywordDAO{db: db}
}

// FindByVideoIDOrGlobal returns keywords specifically tied to this video plus global keywords (video_id IS NULL).
func (d *KeywordDAO) FindByVideoIDOrGlobal(videoID int64) ([]model.RecommendKeyword, error) {
	var keywords []model.RecommendKeyword
	if err := d.db.Where("video_id = ? OR video_id IS NULL", videoID).
		Order("score DESC").Limit(20).Find(&keywords).Error; err != nil {
		return nil, err
	}
	return keywords, nil
}

// FindPopular returns global keywords (video_id IS NULL) ordered by score.
func (d *KeywordDAO) FindPopular() ([]model.RecommendKeyword, error) {
	var keywords []model.RecommendKeyword
	if err := d.db.Where("video_id IS NULL").
		Order("score DESC").Limit(20).Find(&keywords).Error; err != nil {
		return nil, err
	}
	return keywords, nil
}
