package service

// RAGClient RAG 服务接口（预留 Python RAG 实现）
type RAGClient interface {
	// SemanticSearch 语义搜索视频
	// query: 用户搜索词
	// topK:  返回最相似的 K 个视频ID
	SemanticSearch(query string, topK int) ([]ScoredVideo, error)

	// GetRecommendWords 根据视频标题获取推荐词
	GetRecommendWords(videoTitle string) ([]ScoredKeyword, error)

	// HealthCheck 健康检查
	HealthCheck() bool
}

type ScoredVideo struct {
	VideoID int64   `json:"videoId"`
	Score   float64 `json:"score"`
}

type ScoredKeyword struct {
	Keyword string  `json:"keyword"`
	Score   float64 `json:"score"`
}
