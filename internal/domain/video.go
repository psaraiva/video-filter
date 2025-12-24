package domain

//go:generate mockgen -source=video.go -destination=mocks/mock_video_repository.go -package=mocks

type VideoRepository interface {
	GetManifest(videoID string) ([]byte, error)
	GetSegmentPath(filterType, segmentName string) string
}
