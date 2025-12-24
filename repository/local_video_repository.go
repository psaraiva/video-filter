package repository

import (
	"fmt"
	"os"
	"path/filepath"
)

type LocalVideoRepository struct {
	basePath string
}

func NewLocalVideoRepository(basePath string) *LocalVideoRepository {
	return &LocalVideoRepository{basePath: basePath}
}

func (r *LocalVideoRepository) GetManifest(videoID string) ([]byte, error) {
	path := filepath.Join(r.basePath, "original", fmt.Sprintf("%s.m3u8", videoID))
	return os.ReadFile(path)
}

// Flexibility for folder names
func (r *LocalVideoRepository) GetSegmentPath(filterType, segmentName string) string {
	folder := "original"
	switch filterType {
	case "blur":
		folder = "blur"
	case "block":
		folder = "block"
	}

	return filepath.Join(r.basePath, folder, segmentName)
}
