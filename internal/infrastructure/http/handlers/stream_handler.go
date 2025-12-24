package handlers

//go:generate mockgen -source=stream_handler.go -destination=mocks/mock_stream_handler.go -package=mocks

import (
	"fmt"
	"net/http"
	"strings"

	"go-video-filter/internal/domain"

	"github.com/labstack/echo/v4"
)

type SessionProvider interface {
	GetFilterType(sessionID string) string
}

type StreamHandler struct {
	VideoRepository    domain.VideoRepository
	MetadataRepository domain.MetadataRepository
	SessionProvider    SessionProvider
}

func NewStreamHandler(
	VideoRepository domain.VideoRepository,
	MetadataRepository domain.MetadataRepository,
	sessionProvider SessionProvider) *StreamHandler {
	return &StreamHandler{
		VideoRepository:    VideoRepository,
		MetadataRepository: MetadataRepository,
		SessionProvider:    sessionProvider,
	}
}

func (h *StreamHandler) ServeManifest(c echo.Context) error {
	fullID := c.Param("id")
	sessionID := c.QueryParam("session")

	filterType := h.SessionProvider.GetFilterType(sessionID)

	videoID := fullID
	if strings.Contains(fullID, "blur") {
		videoID = strings.ReplaceAll(fullID, "-blur", "")
		filterType = "blur"
	} else if strings.Contains(fullID, "block") {
		videoID = strings.ReplaceAll(fullID, "-block", "")
		filterType = "block"
	} else if strings.Contains(fullID, "-original") {
		videoID = strings.ReplaceAll(fullID, "-original", "")
	}

	content, err := h.VideoRepository.GetManifest(videoID)
	if err != nil {
		return c.JSON(http.StatusNotFound, "Playlist base not found")
	}

	lines := strings.Split(string(content), "\n")
	var finalLines []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasSuffix(trimmed, ".m3u8") || strings.Contains(trimmed, "STREAM-INF") {
			continue
		}

		if strings.HasSuffix(trimmed, ".ts") {
			segmentFilter := "original"
			if h.MetadataRepository.IsSegmentProtected(videoID, trimmed) {
				segmentFilter = filterType
			}

			finalLines = append(finalLines, fmt.Sprintf("/stream/%s/%s?v=%s&session=%s", segmentFilter, trimmed, filterType, sessionID))
		} else if trimmed != "" && !strings.HasSuffix(trimmed, ".m3u8") && !strings.Contains(trimmed, "STREAM-INF") {
			finalLines = append(finalLines, trimmed)
		}
	}

	c.Response().Header().Set(echo.HeaderContentType, "application/x-mpegURL")
	return c.Blob(http.StatusOK, "application/x-mpegURL", []byte(strings.Join(finalLines, "\n")))
}

func (h *StreamHandler) ServeSegment(c echo.Context) error {
	filter := c.Param("filter")
	segmentName := c.Param("segment")

	finalPath := h.VideoRepository.GetSegmentPath(filter, segmentName)

	c.Response().Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	return c.File(finalPath)
}
