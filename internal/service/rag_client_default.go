package service

import "fmt"

// DefaultRAGClient 默认 RAG 客户端（无 RAG 时的降级实现）
// 所有方法返回错误，让 service 层走数据库查询降级逻辑
type DefaultRAGClient struct{}

func (c *DefaultRAGClient) SemanticSearch(query string, topK int) ([]ScoredVideo, error) {
	return nil, fmt.Errorf("RAG service not available")
}

func (c *DefaultRAGClient) GetRecommendWords(videoTitle string) ([]ScoredKeyword, error) {
	return nil, fmt.Errorf("RAG service not available")
}

func (c *DefaultRAGClient) HealthCheck() bool {
	return false
}
