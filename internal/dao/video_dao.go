package dao

import (
	"go-video-server/internal/model"

	"gorm.io/gorm"
)

type VideoDAO struct {
	db *gorm.DB
}

func NewVideoDAO(db *gorm.DB) *VideoDAO {
	return &VideoDAO{db: db}
}

// FindByPage returns videos for the given page (0-based) and page size, ordered by id ascending.
func (d *VideoDAO) FindByPage(page, pageSize int) ([]model.Video, int64, error) {
	var videos []model.Video
	var total int64

	query := d.db.Model(&model.Video{})

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(page * pageSize).Limit(pageSize).Order("id ASC").Find(&videos).Error; err != nil {
		return nil, 0, err
	}

	return videos, total, nil
}

// FindByID returns a single video by primary key.
func (d *VideoDAO) FindByID(id int64) (*model.Video, error) {
	var video model.Video
	if err := d.db.First(&video, id).Error; err != nil {
		return nil, err
	}
	return &video, nil
}

// FindByIDs returns videos matching the given ID list, preserving input order.
func (d *VideoDAO) FindByIDs(ids []int64) ([]model.Video, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	var videos []model.Video
	if err := d.db.Where("id IN ?", ids).Find(&videos).Error; err != nil {
		return nil, err
	}

	// Reorder to match input id order
	idMap := make(map[int64]int, len(ids))
	for i, id := range ids {
		idMap[id] = i
	}

	sorted := make([]model.Video, len(ids))
	for _, v := range videos {
		if idx, ok := idMap[v.ID]; ok {
			sorted[idx] = v
		}
	}

	// Compact: remove nil slots for IDs that were not found in DB
	result := make([]model.Video, 0, len(sorted))
	for _, v := range sorted {
		if v.ID != 0 {
			result = append(result, v)
		}
	}
	return result, nil
}

// SearchByKeyword performs SQL LIKE search on title, author, and tags.
func (d *VideoDAO) SearchByKeyword(keyword string, page, pageSize int) ([]model.Video, int64, error) {
	var videos []model.Video
	var total int64

	pattern := "%" + keyword + "%"
	query := d.db.Model(&model.Video{}).Where(
		"title LIKE ? OR author LIKE ? OR tags LIKE ?",
		pattern, pattern, pattern,
	)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(page * pageSize).Limit(pageSize).Order("id ASC").Find(&videos).Error; err != nil {
		return nil, 0, err
	}

	return videos, total, nil
}

// Count returns total video count.
func (d *VideoDAO) Count() (int64, error) {
	var count int64
	err := d.db.Model(&model.Video{}).Count(&count).Error
	return count, err
}
