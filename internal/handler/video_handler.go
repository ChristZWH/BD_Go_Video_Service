package handler

import (
	"net/http"
	"strconv"

	"go-video-server/internal/service"

	"github.com/gin-gonic/gin"
)

type VideoHandler struct {
	svc *service.VideoService
}

func NewVideoHandler(svc *service.VideoService) *VideoHandler {
	return &VideoHandler{svc: svc}
}

// GetVideoList GET /api/v1/videos?page=0&pageSize=5
func (h *VideoHandler) GetVideoList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "5"))

	if pageSize < 1 {
		pageSize = 5
	}
	if pageSize > 100 {
		pageSize = 100
	}

	result, err := h.svc.GetVideoList(page, pageSize)
	if err != nil {
		code, resp := ErrInternal(err.Error())
		c.JSON(code, resp)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse(result))
}

// GetVideoByID GET /api/v1/videos/:id
func (h *VideoHandler) GetVideoByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		code, resp := ErrBadRequest("invalid video id")
		c.JSON(code, resp)
		return
	}

	video, err := h.svc.GetVideoByID(id)
	if err != nil {
		code, resp := ErrNotFound("video not found")
		c.JSON(code, resp)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse(video))
}
