package model

import "time"

type Video struct {
	ID           int64     `json:"id"            gorm:"primaryKey;autoIncrement;type:int"`
	Title        string    `json:"title"         gorm:"type:varchar(255);not null;index"`
	Author       string    `json:"author"        gorm:"type:varchar(100);not null;index"`
	URL          string    `json:"url"           gorm:"type:varchar(500);not null"`
	CoverURL     string    `json:"coverUrl"      gorm:"column:cover_url;type:varchar(500)"`
	AvatarColor  string    `json:"avatarColor"   gorm:"column:avatar_color;type:varchar(20)"`
	Quality360p  string    `json:"quality360p"   gorm:"column:quality_360p;type:varchar(500)"`
	Quality720p  string    `json:"quality720p"   gorm:"column:quality_720p;type:varchar(500)"`

	LikeCount    int       `json:"likeCount"     gorm:"column:like_count;type:int"`
	CommentCount int       `json:"commentCount"  gorm:"column:comment_count;type:int"`
	CollectCount int       `json:"collectCount"  gorm:"column:collect_count;type:int"`
	ShareCount   int       `json:"shareCount"    gorm:"column:share_count;type:int"`

	Category     string    `json:"category"      gorm:"type:varchar(50);index"`
	Tags         string    `json:"tags"          gorm:"type:varchar(500)"`

	CreatedAt    time.Time `json:"createdAt"     gorm:"column:created_at"`
	UpdatedAt    time.Time `json:"updatedAt"     gorm:"column:updated_at"`
}

func (Video) TableName() string {
	return "videos"
}
