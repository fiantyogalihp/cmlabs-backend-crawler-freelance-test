package controller

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/fiantyogalihp/cmlabs-backend-crawler-freelance-test/internal/model"
	"github.com/fiantyogalihp/cmlabs-backend-crawler-freelance-test/internal/service"
)

type CrawlController struct {
	crawlService service.CrawlService
}

func NewCrawlController(crawlService service.CrawlService) *CrawlController {
	return &CrawlController{crawlService: crawlService}
}

func (c *CrawlController) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (c *CrawlController) CrawlAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	results := c.crawlService.CrawlAll(r.Context())
	writeJSON(w, http.StatusOK, model.CrawlResponse{Results: results})
}

func (c *CrawlController) CrawlOne(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req model.CrawlTarget
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
		return
	}

	targetURL := strings.TrimSpace(req.URL)
	if targetURL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url is required"})
		return
	}

	result := c.crawlService.CrawlOne(r.Context(), targetURL)
	statusCode := http.StatusOK
	if !result.Success {
		statusCode = http.StatusBadGateway
	}
	writeJSON(w, statusCode, model.CrawlResponse{Results: []model.CrawlResult{result}})
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}
