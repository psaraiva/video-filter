package repository

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestJSONMetadataRepository_InternalMapping(t *testing.T) {
	// Setup de ambiente temporário
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "spider-detections.json")

	// Frame 96 -> Seg 004 (96/24)
	// Frame 25 -> Seg 001 (25/24)
	jsonContent := `{
		"frame_96": {"detections": ["spider"]},
		"frame_25": {"detections": ["spider"]}
	}`
	os.WriteFile(jsonPath, []byte(jsonContent), 0644)

	// Instanciação
	fps := 24
	duration := 1
	repo := NewJSONMetadataRepository(jsonPath, fps, duration)

	t.Run("ShouldPopulateInternalMapDirectly", func(t *testing.T) {
		// Acesso íntimo: Verificamos o campo privado 'protectedSegments'
		repo.mu.RLock()
		segments, exists := repo.protectedSegments["spider"]
		repo.mu.RUnlock()

		assert.True(t, exists, "O vídeo 'spider' deveria estar no mapa")
		assert.Contains(t, segments, "seg_004.ts")
		assert.Contains(t, segments, "seg_001.ts")
		assert.Len(t, segments, 2)
	})

	t.Run("ShouldReturnCorrectProtectionStatus", func(t *testing.T) {
		// Teste via API pública
		assert.True(t, repo.IsSegmentProtected("spider", "seg_004.ts"))
		assert.False(t, repo.IsSegmentProtected("spider", "seg_000.ts"))
	})
}
