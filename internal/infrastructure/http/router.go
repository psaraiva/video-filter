package http

import (
	"go-video-filter/internal/infrastructure/http/handlers"
	"path/filepath"

	"github.com/labstack/echo/v4"
)

type RouterConfig struct {
	Echo           *echo.Echo
	StreamHandler  *handlers.StreamHandler
	SessionHandler *handlers.SessionHandler
	ProjectRoot    string
}

func SetupRoutes(routerConfig RouterConfig) {
	e := routerConfig.Echo

	e.GET("/init", routerConfig.SessionHandler.HandleInit)
	e.GET("/playlist/:id", routerConfig.StreamHandler.ServeManifest)
	e.GET("/stream/:filter/:segment", routerConfig.StreamHandler.ServeSegment)
	e.POST("/apply-filter", routerConfig.SessionHandler.HandleApplyFilter)
	e.File("/", filepath.Join(routerConfig.ProjectRoot, "public", "index.html"))
}
