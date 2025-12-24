package handlers

//go:generate mockgen -source=session_handler.go -destination=mocks/mock_session_handler.go -package=mocks

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"sync"

	"github.com/labstack/echo/v4"
)

type SessionHandler struct {
	sessionStore map[string]string
	mutex        sync.RWMutex
}

func NewSessionHandler() *SessionHandler {
	return &SessionHandler{
		sessionStore: make(map[string]string),
	}
}

func (h *SessionHandler) generateFingerprint(c echo.Context) string {
	ip := c.RealIP()
	ua := c.Request().UserAgent()

	hash := sha256.Sum256([]byte(ip + ua))
	return hex.EncodeToString(hash[:])
}

func (h *SessionHandler) HandleInit(c echo.Context) error {
	sessionID := h.generateFingerprint(c)

	h.mutex.Lock()
	defer h.mutex.Unlock()

	filter, exists := h.sessionStore[sessionID]
	if !exists {
		filter = "original"
		h.sessionStore[sessionID] = filter
	}

	return c.JSON(http.StatusOK, map[string]string{
		"sessionID":  sessionID,
		"filterType": filter,
	})
}

func (h *SessionHandler) HandleApplyFilter(c echo.Context) error {
	sessionID := c.QueryParam("session")
	filterType := c.QueryParam("type")

	if sessionID == "" || filterType == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "session and type are required"})
	}

	h.mutex.Lock()
	h.sessionStore[sessionID] = filterType
	h.mutex.Unlock()

	return c.NoContent(http.StatusOK)
}

func (h *SessionHandler) GetFilterType(sessionID string) string {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	if filter, exists := h.sessionStore[sessionID]; exists {
		return filter
	}
	return "original"
}
