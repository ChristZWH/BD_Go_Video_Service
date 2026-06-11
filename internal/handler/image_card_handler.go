package handler

import (
	"net/http"

	"go-video-server/internal/service"

	"github.com/gin-gonic/gin"
)

type ImageCardHandler struct {
	svc *service.FeedService
}

func NewImageCardHandler(svc *service.FeedService) *ImageCardHandler {
	return &ImageCardHandler{svc: svc}
}

// GetImageCards GET /api/v1/imagecards
func (h *ImageCardHandler) GetImageCards(c *gin.Context) {
	cards, err := h.svc.GetImageCards()
	if err != nil {
		code, resp := ErrInternal(err.Error())
		c.JSON(code, resp)
		return
	}

	c.JSON(http.StatusOK, SuccessResponse(
		map[string]interface{}{
			"cards": cards,
		},
	))
}
