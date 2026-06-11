package handler

import (
	"net/http"
	"strconv"

	"go-video-server/internal/service"

	"github.com/gin-gonic/gin"
)

type SearchHandler struct {
	svc *service.VideoService
}

func NewSearchHandler(svc *service.VideoService) *SearchHandler {
	return &SearchHandler{svc: svc}
}

// SearchVideos GET /api/v1/search?keyword=xxx&page=0&pageSize=20
func (h *SearchHandler) SearchVideos(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		code, resp := ErrBadRequest("keyword is required")
		c.JSON(code, resp)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	result, err := h.svc.SearchVideos(keyword, page, pageSize)
	if err != nil {
		code, resp := ErrInternal(err.Error())
		c.JSON(code, resp)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse(result))
}

// GetRecommendByVideo GET /api/v1/recommend/:videoId
func (h *SearchHandler) GetRecommendByVideo(c *gin.Context) {
	videoID, err := strconv.ParseInt(c.Param("videoId"), 10, 64)
	if err != nil {
		code, resp := ErrBadRequest("invalid video id")
		c.JSON(code, resp)
		return
	}

	result, err := h.svc.GetRecommendKeywords(videoID)
	if err != nil {
		code, resp := ErrInternal(err.Error())
		c.JSON(code, resp)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse(result))
}

// GetPopularKeywords GET /api/v1/recommend/popular
func (h *SearchHandler) GetPopularKeywords(c *gin.Context) {
	result, err := h.svc.GetPopularKeywords()
	if err != nil {
		code, resp := ErrInternal(err.Error())
		c.JSON(code, resp)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse(result))
}
