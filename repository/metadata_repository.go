package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const patternFrameKey = "frame_%d"

type JSONMetadataRepository struct {
	protectedSegments map[string]map[string]struct{}
	fps               int
	segmentDuration   int
	mu                sync.RWMutex
}

func NewJSONMetadataRepository(filePath string, fps, segmentDuration int) *JSONMetadataRepository {
	repo := &JSONMetadataRepository{
		protectedSegments: make(map[string]map[string]struct{}),
		fps:               fps,
		segmentDuration:   segmentDuration,
	}

	if err := repo.load(filePath); err != nil {
		panic(fmt.Sprintf("Config fail: Load metadata %s: %v", filePath, err))
	}

	return repo
}

func (r *JSONMetadataRepository) load(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	var rawDetections map[string]interface{}
	if err := json.Unmarshal(data, &rawDetections); err != nil {
		return err
	}

	framesPerSegment := r.fps * r.segmentDuration
	if framesPerSegment <= 0 {
		framesPerSegment = r.fps
	}

	segments := make(map[string]struct{})
	for frameKey := range rawDetections {
		var frameIdx int
		_, err := fmt.Sscanf(frameKey, patternFrameKey, &frameIdx)
		if err != nil {
			continue
		}

		segmentIdx := frameIdx / framesPerSegment
		segmentName := fmt.Sprintf("seg_%03d.ts", segmentIdx)

		segments[segmentName] = struct{}{}
	}

	fileName := filepath.Base(filePath)
	videoID := strings.Split(fileName, "-")[0]
	r.mu.Lock()
	r.protectedSegments[videoID] = segments
	r.mu.Unlock()

	return nil
}

func (r *JSONMetadataRepository) IsSegmentProtected(videoID, segmentName string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if segments, ok := r.protectedSegments[videoID]; ok {
		_, exists := segments[segmentName]
		return exists
	}
	return false
}
