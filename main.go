package main

import (
	"fmt"
	"go-video-filter/internal/infrastructure/config"
	httpAdapter "go-video-filter/internal/infrastructure/http"
	"go-video-filter/internal/infrastructure/http/handlers"
	"go-video-filter/repository"
	"os"
	"path/filepath"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

var (
	projectRoot  string
	SessionStore = make(map[string]string)
)

func init() {
	executablePath, _ := os.Getwd()
	projectRoot = filepath.Dir(executablePath)
}

func main() {
	cfg := config.Load()

	// repositories
	videoRepo := repository.NewLocalVideoRepository(cfg.VideoPath)
	metaRepo := repository.NewJSONMetadataRepository(cfg.MetadataPath, cfg.FPS, cfg.SegmentDuration)

	// handlers
	sessionHdl := handlers.NewSessionHandler()
	streamHdl := handlers.NewStreamHandler(
		videoRepo,
		metaRepo,
		sessionHdl,
	)

	e := echo.New()

	httpAdapter.SetupRoutes(httpAdapter.RouterConfig{
		Echo:           e,
		StreamHandler:  streamHdl,
		SessionHandler: sessionHdl,
		ProjectRoot:    cfg.ProjectRoot,
	})

	address := fmt.Sprintf(":%s", cfg.Port)
	fmt.Printf("Server starting on http://localhost%s\n", address)

	if cfg.Debug {
		fmt.Println("🗺️  Mapa de Rotas Carregado:")
		for _, route := range e.Routes() {
			fmt.Printf("   [%s] %s\n", route.Method, route.Path)
		}
	}

	e.Debug = cfg.Debug
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:  true,
		LogURI:     true,
		LogMethod:  true,
		LogLatency: true,
		LogError:   true,

		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			if cfg.Debug {
				fmt.Printf("DEBUG: [%s] %s | STATUS: %d | TIME: %v\n",
					v.Method, v.URI, v.Status, v.Latency)
			}
			if v.Error != nil {
				fmt.Printf("ERROR: %v\n", v.Error)
			}
			return nil
		},
	}))

	e.Logger.Fatal(e.Start(address))
}
