package service

import (
	"go-video-server/internal/dao"
	"go-video-server/internal/model"
)

type FeedService struct {
	videoDAO     *dao.VideoDAO
	imageCardDAO *dao.ImageCardDAO
}

func NewFeedService(videoDAO *dao.VideoDAO, imageCardDAO *dao.ImageCardDAO) *FeedService {
	return &FeedService{
		videoDAO:     videoDAO,
		imageCardDAO: imageCardDAO,
	}
}

// FeedItem 混合 Feed 流中的单个条目
type FeedItem struct {
	Type string      `json:"type"` // "video" or "image_card"
	Data interface{} `json:"data"`
}

// FeedResponse 混合 Feed 流响应
type FeedResponse struct {
	Items       []FeedItem `json:"items"`
	CurrentPage int        `json:"currentPage"`
	HasMore     bool       `json:"hasMore"`
}

// ImageCardResponse 图片卡片响应视图（避免循环引用和暴露内部字段）
type ImageCardResponse struct {
	ID         int64       `json:"id"`
	Title      string      `json:"title"`
	ImageURLs  []ImageURLView `json:"imageUrls"`
	ImageCount int         `json:"imageCount"`
	Position   int         `json:"position"`
}

type ImageURLView struct {
	URL       string `json:"url"`
	SortOrder int    `json:"sortOrder"`
}

// GetMixedFeed 获取混合视频+图片卡片的 Feed 流
func (s *FeedService) GetMixedFeed(page, pageSize, imageInterval int) (*FeedResponse, error) {
	// 1. 获取视频分页
	videos, total, err := s.videoDAO.FindByPage(page, pageSize)
	if err != nil {
		return nil, err
	}

	// 2. 获取全部图片卡片（图片卡片数量少，全量加载即可）
	imageCards, err := s.imageCardDAO.FindAll()
	if err != nil {
		return nil, err
	}

	// 3. 混合（与 Android 端 MainPresenter.mixFeedItems() 逻辑一致）
	items := s.mixItems(videos, imageCards, page*pageSize, imageInterval)

	hasMore := (page+1)*pageSize < int(total)

	return &FeedResponse{
		Items:       items,
		CurrentPage: page,
		HasMore:     hasMore,
	}, nil
}

// mixItems 将视频和图片卡片混合排列
// globalOffset: 当前分页之前有多少条视频（用于计算全局位置）
// interval: 每 N 个视频插入一张图片卡片
func (s *FeedService) mixItems(videos []model.Video, cards []model.ImageCard, globalOffset, interval int) []FeedItem {
	var items []FeedItem
	cardIndex := 0

	for i, video := range videos {
		items = append(items, FeedItem{Type: "video", Data: video})

		// globalOffset + i + 1 = 该视频在全部视频列表中的序号（从 1 开始）
		if interval > 0 && (globalOffset+i+1)%interval == 0 && cardIndex < len(cards) {
			items = append(items, FeedItem{Type: "image_card", Data: toImageCardResponse(&cards[cardIndex])})
			cardIndex++
		}
	}
	return items
}

// GetImageCards 获取所有图片卡片
func (s *FeedService) GetImageCards() ([]ImageCardResponse, error) {
	cards, err := s.imageCardDAO.FindAll()
	if err != nil {
		return nil, err
	}

	result := make([]ImageCardResponse, len(cards))
	for i, card := range cards {
		result[i] = toImageCardResponse(&card)
	}
	return result, nil
}

func toImageCardResponse(card *model.ImageCard) ImageCardResponse {
	urls := make([]ImageURLView, len(card.ImageURLs))
	for j, u := range card.ImageURLs {
		urls[j] = ImageURLView{
			URL:       u.URL,
			SortOrder: u.SortOrder,
		}
	}
	return ImageCardResponse{
		ID:         card.ID,
		Title:      card.Title,
		ImageURLs:  urls,
		ImageCount: len(urls),
		Position:   card.Position,
	}
}
