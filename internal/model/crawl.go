package model

import "time"

type CrawlTarget struct {
	URL string `json:"url"`
}

type CrawlRequest struct {
	Targets []CrawlTarget `json:"targets"`
}

type CrawlResult struct {
	URL        string        `json:"url"`
	OutputPath string        `json:"output_path,omitempty"`
	Duration   time.Duration `json:"duration"`
	Success    bool          `json:"success"`
	Error      string        `json:"error,omitempty"`
}

type CrawlResponse struct {
	Results []CrawlResult `json:"results"`
}
