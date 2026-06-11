package router

import (
	"go-video-server/internal/handler"
	"go-video-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(
	videoHandler *handler.VideoHandler,
	feedHandler *handler.FeedHandler,
	searchHandler *handler.SearchHandler,
	imageCardHandler *handler.ImageCardHandler,
) *gin.Engine {
	r := gin.Default()

	// Global middleware
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1
	v1 := r.Group("/api/v1")
	{
		// Videos
		v1.GET("/videos", videoHandler.GetVideoList)
		v1.GET("/videos/:id", videoHandler.GetVideoByID)

		// Feed (mixed video + image cards)
		v1.GET("/feed", feedHandler.GetFeed)

		// Search
		v1.GET("/search", searchHandler.SearchVideos)

		// Recommend (note: /popular must be registered before /:videoId)
		v1.GET("/recommend/popular", searchHandler.GetPopularKeywords)
		v1.GET("/recommend/:videoId", searchHandler.GetRecommendByVideo)

		// Image cards
		v1.GET("/imagecards", imageCardHandler.GetImageCards)
	}

	return r
}
