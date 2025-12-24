package domain

//go:generate mockgen -source=metadata.go -destination=mocks/mock_metadata_repository.go -package=mocks

type MetadataRepository interface {
	IsSegmentProtected(videoID, segmentName string) bool
}
