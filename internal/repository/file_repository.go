package repository

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type FileRepository interface {
	SaveHTML(domain string, html string) (string, error)
}

type fileRepository struct {
	baseDir string
}

func NewFileRepository(baseDir string) FileRepository {
	return &fileRepository{baseDir: baseDir}
}

func (r *fileRepository) SaveHTML(domain string, html string) (string, error) {
	safeDomain := strings.TrimSpace(domain)
	if safeDomain == "" {
		return "", fmt.Errorf("domain cannot be empty")
	}

	targetDir := filepath.Join(r.baseDir, safeDomain)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return "", fmt.Errorf("create output directory: %w", err)
	}

	outputPath := filepath.Join(targetDir, "index.html")
	if err := os.WriteFile(outputPath, []byte(html), 0o644); err != nil {
		return "", fmt.Errorf("write html output: %w", err)
	}

	return outputPath, nil
}
