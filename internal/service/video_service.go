package service

import (
	"go-video-server/internal/dao"
	"go-video-server/internal/model"
)

type VideoService struct {
	videoDAO   *dao.VideoDAO
	keywordDAO *dao.KeywordDAO
	ragClient  RAGClient
}

func NewVideoService(videoDAO *dao.VideoDAO, keywordDAO *dao.KeywordDAO, ragClient RAGClient) *VideoService {
	return &VideoService{
		videoDAO:   videoDAO,
		keywordDAO: keywordDAO,
		ragClient:  ragClient,
	}
}

// VideoListResponse 分页视频列表响应
type VideoListResponse struct {
	Videos      []model.Video `json:"videos"`
	CurrentPage int           `json:"currentPage"`
	PageSize    int           `json:"pageSize"`
	TotalCount  int64         `json:"totalCount"`
	HasMore     bool          `json:"hasMore"`
}

// SearchResponse 搜索响应
type SearchResponse struct {
	Keyword     string        `json:"keyword"`
	Videos      []model.Video `json:"videos"`
	TotalCount  int64         `json:"totalCount"`
	CurrentPage int           `json:"currentPage"`
	HasMore     bool          `json:"hasMore"`
}

// RecommendResponse 推荐关键词响应
type RecommendResponse struct {
	VideoID  int64             `json:"videoId,omitempty"`
	Keywords []KeywordResponse `json:"keywords"`
}

type KeywordResponse struct {
	Keyword string  `json:"keyword"`
	Source  string  `json:"source"`
	Score   float64 `json:"score"`
}

// PopularKeywordsResponse 热门关键词响应
type PopularKeywordsResponse struct {
	Keywords []string `json:"keywords"`
}

// GetVideoList 获取视频分页列表
func (s *VideoService) GetVideoList(page, pageSize int) (*VideoListResponse, error) {
	videos, total, err := s.videoDAO.FindByPage(page, pageSize)
	if err != nil {
		return nil, err
	}

	return &VideoListResponse{
		Videos:      videos,
		CurrentPage: page,
		PageSize:    pageSize,
		TotalCount:  total,
		HasMore:     (page+1)*pageSize < int(total),
	}, nil
}

// GetVideoByID 获取单个视频
func (s *VideoService) GetVideoByID(id int64) (*model.Video, error) {
	return s.videoDAO.FindByID(id)
}

// SearchVideos 搜索视频（RAG 优先，失败降级 SQL LIKE）
func (s *VideoService) SearchVideos(keyword string, page, pageSize int) (*SearchResponse, error) {
	// 1. 尝试 RAG 语义搜索
	scored, err := s.ragClient.SemanticSearch(keyword, 20)
	if err == nil && len(scored) > 0 {
		// RAG 成功 → 用返回的 videoID 列表去数据库查完整数据
		ids := make([]int64, len(scored))
		for i, sv := range scored {
			ids[i] = sv.VideoID
		}
		videos, _ := s.videoDAO.FindByIDs(ids)
		// Apply pagination on RAG results
		total := int64(len(videos))
		start := page * pageSize
		if start > len(videos) {
			start = len(videos)
		}
		end := start + pageSize
		if end > len(videos) {
			end = len(videos)
		}
		return &SearchResponse{
			Keyword:     keyword,
			Videos:      videos[start:end],
			TotalCount:  total,
			CurrentPage: page,
			HasMore:     (page+1)*pageSize < int(total),
		}, nil
	}

	// 2. RAG 不可用 → 降级到 SQL LIKE
	return s.searchBySQL(keyword, page, pageSize)
}

// searchBySQL 降级方案：直接用 SQL LIKE 搜索
func (s *VideoService) searchBySQL(keyword string, page, pageSize int) (*SearchResponse, error) {
	videos, total, err := s.videoDAO.SearchByKeyword(keyword, page, pageSize)
	if err != nil {
		return nil, err
	}

	return &SearchResponse{
		Keyword:     keyword,
		Videos:      videos,
		TotalCount:  total,
		CurrentPage: page,
		HasMore:     (page+1)*pageSize < int(total),
	}, nil
}

// GetRecommendKeywords 获取当前视频相关推荐词 + 全局推荐词
func (s *VideoService) GetRecommendKeywords(videoID int64) (*RecommendResponse, error) {
	keywords, err := s.keywordDAO.FindByVideoIDOrGlobal(videoID)
	if err != nil {
		return nil, err
	}

	// 冷启动兜底：数据库没有任何推荐词时返回默认词
	if len(keywords) == 0 {
		return &RecommendResponse{
			VideoID: videoID,
			Keywords: []KeywordResponse{
				{Keyword: "大兔子", Source: "default", Score: 1.0},
				{Keyword: "汽车评测", Source: "default", Score: 1.0},
				{Keyword: "美食探店", Source: "default", Score: 1.0},
				{Keyword: "旅行Vlog", Source: "default", Score: 1.0},
				{Keyword: "宠物日常", Source: "default", Score: 1.0},
				{Keyword: "数码评测", Source: "default", Score: 1.0},
			},
		}, nil
	}

	kwResp := make([]KeywordResponse, len(keywords))
	for i, kw := range keywords {
		kwResp[i] = KeywordResponse{
			Keyword: kw.Keyword,
			Source:  kw.Source,
			Score:   kw.Score,
		}
	}

	return &RecommendResponse{
		VideoID:  videoID,
		Keywords: kwResp,
	}, nil
}

// GetPopularKeywords 获取全局热门推荐词
func (s *VideoService) GetPopularKeywords() (*PopularKeywordsResponse, error) {
	keywords, err := s.keywordDAO.FindPopular()
	if err != nil {
		return nil, err
	}

	if len(keywords) == 0 {
		return &PopularKeywordsResponse{
			Keywords: []string{"大兔子", "汽车评测", "美食探店", "旅行Vlog", "宠物日常", "数码评测"},
		}, nil
	}

	kwStrings := make([]string, len(keywords))
	for i, kw := range keywords {
		kwStrings[i] = kw.Keyword
	}

	return &PopularKeywordsResponse{
		Keywords: kwStrings,
	}, nil
}
