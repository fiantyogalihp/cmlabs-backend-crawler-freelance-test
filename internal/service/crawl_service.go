package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/fiantyogalihp/cmlabs-backend-crawler-freelance-test/internal/crawler"
	"github.com/fiantyogalihp/cmlabs-backend-crawler-freelance-test/internal/model"
	"github.com/fiantyogalihp/cmlabs-backend-crawler-freelance-test/internal/repository"
)

type crawlTarget struct {
	PrimaryURL string
	Fallbacks  []string
}

var defaultTargets = []crawlTarget{
	{
		PrimaryURL: "https://cmlabs.co",
	},
	{
		PrimaryURL: "https://sequence.day",
	},
	{
		PrimaryURL: "https://unsplash.com",
		Fallbacks: []string{
			"https://www.pexels.com",
		},
	},
}

type CrawlService interface {
	CrawlAll(ctx context.Context) []model.CrawlResult
	CrawlOne(ctx context.Context, targetURL string) model.CrawlResult
}

type crawlService struct {
	browserClient crawler.BrowserClient
	fileRepo      repository.FileRepository
}

func NewCrawlService(browserClient crawler.BrowserClient, fileRepo repository.FileRepository) CrawlService {
	return &crawlService{
		browserClient: browserClient,
		fileRepo:      fileRepo,
	}
}

func (s *crawlService) CrawlAll(ctx context.Context) []model.CrawlResult {
	results := make([]model.CrawlResult, 0, len(defaultTargets))
	for _, target := range defaultTargets {
		results = append(results, s.crawlTargetWithFallback(ctx, target))
	}
	return results
}

func (s *crawlService) CrawlOne(ctx context.Context, targetURL string) model.CrawlResult {
	return s.crawlTargetWithFallback(ctx, crawlTarget{PrimaryURL: targetURL})
}

func (s *crawlService) crawlTargetWithFallback(ctx context.Context, target crawlTarget) model.CrawlResult {
	candidateURLs := append([]string{target.PrimaryURL}, target.Fallbacks...)
	var lastResult model.CrawlResult

	for _, candidateURL := range candidateURLs {
		result, err := s.crawlSingleURL(ctx, candidateURL)
		if result.Success {
			return result
		}
		lastResult = result

		if !errors.Is(err, crawler.ErrAccessDenied) {
			return result
		}
	}

	return lastResult
}

func (s *crawlService) crawlSingleURL(ctx context.Context, targetURL string) (model.CrawlResult, error) {
	startTime := time.Now()
	result := model.CrawlResult{
		URL:     targetURL,
		Success: false,
	}

	parsedURL, err := url.Parse(strings.TrimSpace(targetURL))
	if err != nil || parsedURL.Host == "" {
		result.Duration = time.Since(startTime)
		result.Error = "invalid target URL"
		return result, nil
	}

	html, err := s.browserClient.RenderHTML(ctx, targetURL)
	if err != nil {
		result.Duration = time.Since(startTime)
		result.Error = err.Error()
		return result, err
	}
	if looksBlockedHTML(html) {
		result.Duration = time.Since(startTime)
		result.Error = fmt.Sprintf("%v for %s", crawler.ErrAccessDenied, targetURL)
		return result, crawler.ErrAccessDenied
	}

	outputPath, err := s.fileRepo.SaveHTML(parsedURL.Host, html)
	if err != nil {
		result.Duration = time.Since(startTime)
		result.Error = fmt.Sprintf("save html failed: %v", err)
		return result, nil
	}

	result.Duration = time.Since(startTime)
	result.Success = true
	result.OutputPath = outputPath
	return result, nil
}

func looksBlockedHTML(html string) bool {
	normalized := strings.ToLower(html)
	blockKeywords := []string{
		"access denied",
		"forbidden",
		"request blocked",
		"temporarily blocked",
		"botstopper",
	}

	for _, keyword := range blockKeywords {
		if strings.Contains(normalized, keyword) {
			return true
		}
	}

	return false
}
