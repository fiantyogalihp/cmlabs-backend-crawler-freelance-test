package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/fiantyogalihp/cmlabs-backend-crawler-freelance-test/internal/controller"
	"github.com/fiantyogalihp/cmlabs-backend-crawler-freelance-test/internal/crawler"
	"github.com/fiantyogalihp/cmlabs-backend-crawler-freelance-test/internal/repository"
	"github.com/fiantyogalihp/cmlabs-backend-crawler-freelance-test/internal/service"
)

func main() {
	port := getEnv("APP_PORT", "8080")
	outputDir := getEnv("OUTPUT_DIR", "output")
	crawlTimeoutSec := getEnvAsInt("CRAWL_TIMEOUT_SEC", 30)

	browserClient := crawler.NewChromedpClient(time.Duration(crawlTimeoutSec) * time.Second)
	fileRepo := repository.NewFileRepository(outputDir)
	crawlService := service.NewCrawlService(browserClient, fileRepo)
	crawlController := controller.NewCrawlController(crawlService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", crawlController.Health)
	mux.HandleFunc("POST /api/crawl", crawlController.CrawlAll)
	mux.HandleFunc("POST /api/crawl/one", crawlController.CrawlOne)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("crawler API running on :%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

func getEnv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
