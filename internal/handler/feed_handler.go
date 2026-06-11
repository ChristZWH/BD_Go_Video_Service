package handler

import (
	"net/http"
	"strconv"

	"go-video-server/internal/service"

	"github.com/gin-gonic/gin"
)

type FeedHandler struct {
	svc *service.FeedService
}

func NewFeedHandler(svc *service.FeedService) *FeedHandler {
	return &FeedHandler{svc: svc}
}

// GetFeed GET /api/v1/feed?page=0&pageSize=5&imageInterval=3
func (h *FeedHandler) GetFeed(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "5"))
	imageInterval, _ := strconv.Atoi(c.DefaultQuery("imageInterval", "3"))

	if pageSize < 1 {
		pageSize = 5
	}
	if pageSize > 100 {
		pageSize = 100
	}

	result, err := h.svc.GetMixedFeed(page, pageSize, imageInterval)
	if err != nil {
		code, resp := ErrInternal(err.Error())
		c.JSON(code, resp)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse(result))
}
