package main

import (
	"fmt"
	"log"

	"go-video-server/config"
	"go-video-server/internal/dao"
	"go-video-server/internal/database"
	"go-video-server/internal/handler"
	"go-video-server/internal/router"
	"go-video-server/internal/service"
)

func main() {
	// 1. Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Init database
	db, err := database.Init(cfg)
	if err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}

	// 3. Dependency injection (manual wiring)
	// DAOs
	videoDAO := dao.NewVideoDAO(db)
	imageCardDAO := dao.NewImageCardDAO(db)
	keywordDAO := dao.NewKeywordDAO(db)

	// RAG client (default — no RAG available, falls back to SQL)
	ragClient := &service.DefaultRAGClient{}

	// Services
	videoSvc := service.NewVideoService(videoDAO, keywordDAO, ragClient)
	feedSvc := service.NewFeedService(videoDAO, imageCardDAO)

	// Handlers
	videoHandler := handler.NewVideoHandler(videoSvc)
	feedHandler := handler.NewFeedHandler(feedSvc)
	searchHandler := handler.NewSearchHandler(videoSvc)
	imageCardHandler := handler.NewImageCardHandler(feedSvc)

	// 4. Setup router
	r := router.Setup(videoHandler, feedHandler, searchHandler, imageCardHandler)

	// 5. Start server
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("🚀 Go Video Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
