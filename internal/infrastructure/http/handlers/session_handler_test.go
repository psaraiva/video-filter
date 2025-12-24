package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestSessionHandler_HandleInit(t *testing.T) {
	e := echo.New()
	h := NewSessionHandler()

	tests := []struct {
		name           string
		userAgent      string
		remoteIP       string
		preSeedFilter  string
		expectedFilter string
	}{
		{
			name:           "ShouldInitializeOriginal_WhenSessionIsNew",
			userAgent:      "Mozilla/5.0-Chrome-125",
			remoteIP:       "192.168.1.1",
			preSeedFilter:  "",
			expectedFilter: "original",
		},
		{
			name:           "ShouldRecoverFilter_WhenSessionAlreadyExists",
			userAgent:      "Mozilla/5.0-Safari-125",
			remoteIP:       "10.0.0.5",
			preSeedFilter:  "blur",
			expectedFilter: "blur",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/init", nil)
			req.Header.Set("User-Agent", tt.userAgent)
			req.RemoteAddr = tt.remoteIP + ":1234"

			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			if tt.preSeedFilter != "" {
				sid := h.generateFingerprint(c)
				h.mutex.Lock()
				h.sessionStore[sid] = tt.preSeedFilter
				h.mutex.Unlock()
			}

			if assert.NoError(t, h.HandleInit(c)) {
				assert.Equal(t, http.StatusOK, rec.Code)
				var resp map[string]string
				json.Unmarshal(rec.Body.Bytes(), &resp)

				assert.Equal(t, tt.expectedFilter, resp["filterType"])
				assert.NotEmpty(t, resp["sessionID"])
			}
		})
	}
}

func TestSessionHandler_HandleApplyFilter(t *testing.T) {
	e := echo.New()
	h := NewSessionHandler()

	tests := []struct {
		name           string
		sessionID      string
		filterType     string
		expectedStatus int
	}{
		{
			name:           "ShouldReturnOK_WhenParametersAreValid",
			sessionID:      "test-uuid-001",
			filterType:     "block",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "ShouldReturnBadRequest_WhenSessionIDIsMissing",
			sessionID:      "",
			filterType:     "blur",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "ShouldReturnBadRequest_WhenFilterTypeIsMissing",
			sessionID:      "test-uuid-001",
			filterType:     "",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/apply-filter?session=" + tt.sessionID + "&type=" + tt.filterType
			req := httptest.NewRequest(http.MethodPost, url, nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			err := h.HandleApplyFilter(c)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, rec.Code)
		})
	}
}
