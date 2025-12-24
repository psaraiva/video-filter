package repository

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLocalVideoRepository_GetManifest(t *testing.T) {
	// Cria um diretório temporário que será removido automaticamente após o teste
	tmpDir := t.TempDir()

	// Simula a estrutura de pastas do Lab: base/original/
	originalPath := filepath.Join(tmpDir, "original")
	err := os.MkdirAll(originalPath, 0755)
	assert.NoError(t, err)

	// Cria um arquivo de manifesto fake
	videoID := "spider-test"
	expectedContent := "#EXTM3U\n#EXT-X-VERSION:3\nseg_001.ts"
	manifestFile := filepath.Join(originalPath, videoID+".m3u8")
	err = os.WriteFile(manifestFile, []byte(expectedContent), 0644)
	assert.NoError(t, err)

	repo := NewLocalVideoRepository(tmpDir)

	t.Run("ShouldReadManifestFromDisk", func(t *testing.T) {
		content, err := repo.GetManifest(videoID)

		assert.NoError(t, err)
		assert.Equal(t, expectedContent, string(content))
	})

	t.Run("ShouldReturnError_WhenManifestMissing", func(t *testing.T) {
		_, err := repo.GetManifest("video-que-nao-existe")
		assert.Error(t, err)
		assert.True(t, os.IsNotExist(err))
	})
}

func TestLocalVideoRepository_GetSegmentPath(t *testing.T) {
	basePath := "/mnt/videos"
	repo := NewLocalVideoRepository(basePath)
	segment := "seg_005.ts"

	tests := []struct {
		name         string
		filterType   string
		expectedPath string
	}{
		{
			name:         "ShouldPathToOriginalFolder",
			filterType:   "original",
			expectedPath: filepath.Join(basePath, "original", segment),
		},
		{
			name:         "ShouldPathToBlurFolder",
			filterType:   "blur",
			expectedPath: filepath.Join(basePath, "blur", segment),
		},
		{
			name:         "ShouldPathToBlockFolder",
			filterType:   "block",
			expectedPath: filepath.Join(basePath, "block", segment),
		},
		{
			name:         "ShouldDefaultToOriginal_WhenFilterIsUnknown",
			filterType:   "unknown",
			expectedPath: filepath.Join(basePath, "original", segment),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := repo.GetSegmentPath(tt.filterType, segment)
			assert.Equal(t, tt.expectedPath, path)
		})
	}
}
