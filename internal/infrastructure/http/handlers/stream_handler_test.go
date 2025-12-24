package handlers_test

import (
	"go-video-filter/internal/infrastructure/http/handlers"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-video-filter/internal/domain/mocks"
	domainMocks "go-video-filter/internal/domain/mocks"
	handlerMocks "go-video-filter/internal/infrastructure/http/handlers/mocks"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestStreamHandler_ServeManifest(t *testing.T) {
	e := echo.New()

	tests := []struct {
		name           string
		fullID         string
		sessionID      string
		mockFilter     string
		mockManifest   string
		expectedVideo  string
		expectedStatus int
	}{
		{
			name:           "ShouldCleanBlurSuffixCorrecty",
			fullID:         "spider-blur",
			sessionID:      "sess-123",
			mockFilter:     "blur",
			mockManifest:   "#EXTM3U\nseg_001.ts",
			expectedVideo:  "spider",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "ShouldHandleNoSuffixCorrectly",
			fullID:         "spider",
			sessionID:      "sess-123",
			mockFilter:     "original",
			mockManifest:   "#EXTM3U\nseg_001.ts",
			expectedVideo:  "spider",
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			mockVideoRepository := domainMocks.NewMockVideoRepository(ctrl)
			mockMetadataRepository := domainMocks.NewMockMetadataRepository(ctrl)
			mockSessionProvider := handlerMocks.NewMockSessionProvider(ctrl)

			mockSessionProvider.EXPECT().
				GetFilterType(tt.sessionID).
				Return(tt.mockFilter).
				AnyTimes()

			mockVideoRepository.EXPECT().
				GetManifest(tt.expectedVideo).
				Return([]byte(tt.mockManifest), nil).
				Times(1)

			mockMetadataRepository.EXPECT().
				IsSegmentProtected(tt.expectedVideo, gomock.Any()).
				Return(false).
				AnyTimes()

			req := httptest.NewRequest(http.MethodGet, "/playlist/"+tt.fullID+"?session="+tt.sessionID, nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			c.SetParamNames("id")
			c.SetParamValues(tt.fullID)

			h := handlers.NewStreamHandler(mockVideoRepository, mockMetadataRepository, mockSessionProvider)
			err := h.ServeManifest(c)

			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, rec.Code)
		})
	}
}

func TestStreamHandler_ServeSegment(t *testing.T) {
	e := echo.New()

	t.Run("ShouldSetCorrectHeaders_WhenServingSegment", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockVideoRepo := mocks.NewMockVideoRepository(ctrl)

		mockVideoRepo.EXPECT().
			GetSegmentPath("blur", "seg_004.ts").
			Return("/tmp/fake_path/seg_004.ts").
			Times(1)

		req := httptest.NewRequest(http.MethodGet, "/stream/blur/seg_004.ts", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetParamNames("filter", "segment")
		c.SetParamValues("blur", "seg_004.ts")

		h := handlers.NewStreamHandler(mockVideoRepo, nil, nil)
		_ = h.ServeSegment(c)

		assert.Equal(t, "public, max-age=31536000, immutable", rec.Header().Get("Cache-Control"))
	})
}
