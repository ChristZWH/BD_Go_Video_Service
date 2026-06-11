package dao

import (
	"go-video-server/internal/model"

	"gorm.io/gorm"
)

type ImageCardDAO struct {
	db *gorm.DB
}

func NewImageCardDAO(db *gorm.DB) *ImageCardDAO {
	return &ImageCardDAO{db: db}
}

// FindAll returns all image cards with their image URLs preloaded.
func (d *ImageCardDAO) FindAll() ([]model.ImageCard, error) {
	var cards []model.ImageCard
	if err := d.db.Preload("ImageURLs").Order("position ASC").Find(&cards).Error; err != nil {
		return nil, err
	}
	return cards, nil
}

// FindByID returns a single image card with image URLs.
func (d *ImageCardDAO) FindByID(id int64) (*model.ImageCard, error) {
	var card model.ImageCard
	if err := d.db.Preload("ImageURLs").First(&card, id).Error; err != nil {
		return nil, err
	}
	return &card, nil
}
