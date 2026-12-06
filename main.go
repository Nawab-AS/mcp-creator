package main

import (
	"embed"
	"fmt"
	"math"
	"mcp-creator/backend"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if err := createStorageDir(); err != nil {
		panic(fmt.Errorf("failed to create storage directory: %w", err))
	}

	// Create an instance of the app structure
	app := application.New(application.Options{
		Name: "mcp-creator",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})
	app.RegisterService(application.NewService(backend.New(app)))

	windowOptions := application.WebviewWindowOptions{
		Title:         "MCP-Creator",
		DisableResize: false,

		// keep aspect ratio (16:9)
		Width:  16 * 55,
		Height: 9 * 55,

		MinWidth:  16 * 30,
		MinHeight: 9 * 30,

		MaxWidth:  16 * 150,
		MaxHeight: 9 * 150,
	}
	if runtime.GOOS == "linux" {
		windowOptions.Linux.WindowDidMoveDebounceMS = 16
	}
	mainWindow := app.Window.NewWithOptions(windowOptions)

	lastWidth, lastHeight := 16*55, 9*55
	lastZoom := 1.0
	mainWindow.OnWindowEvent(events.Common.WindowDidResize, func(event *application.WindowEvent) {
		widthRaw, heightRaw := mainWindow.Size()
		if widthRaw <= 0 || heightRaw <= 0 {
			return
		}

		width, height := resizeDimensionsToAspect(widthRaw, heightRaw, lastWidth, lastHeight)
		lastWidth, lastHeight = widthRaw, heightRaw
		if runtime.GOOS != "linux" && (width != widthRaw || height != heightRaw) {
			mainWindow.SetSize(width, height)
		}

		zoomWidth := float64(width)
		if runtime.GOOS == "linux" {
			zoomWidth = math.Min(float64(widthRaw), float64(heightRaw)*16.0/9.0)
		}
		zoom := zoomWidth / (16 * 55)
		if zoom != lastZoom {
			if runtime.GOOS == "linux" {
				zoomValue := strconv.FormatFloat(zoom, 'f', -1, 64)
				mainWindow.ExecJS(fmt.Sprintf(
					"document.querySelector('#app.linux-layout')?.style.setProperty('--app-zoom', '%s')",
					zoomValue,
				))
			} else {
				mainWindow.SetZoom(zoom)
			}
			lastZoom = zoom
		}
	})

	err := app.Run()
	if err != nil {
		panic(err)
	}
}

func resizeDimensionsToAspect(width, height, previousWidth, previousHeight int) (int, int) {
	if width <= 0 || height <= 0 {
		return width, height
	}

	if int(math.Round(float64(height)*16.0/9.0)) == width ||
		int(math.Round(float64(width)*9.0/16.0)) == height {
		return width, height
	}

	widthChange := math.Abs(float64(width - previousWidth))
	heightChangeInWidth := math.Abs(float64(height-previousHeight)) * 16.0 / 9.0
	if widthChange == 0 && heightChangeInWidth == 0 {
		return width, height
	}

	if widthChange >= heightChangeInWidth {
		return width, int(math.Round(float64(width) * 9.0 / 16.0))
	}
	return int(math.Round(float64(height) * 16.0 / 9.0)), height
}

func createStorageDir() error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("could not get user config dir: %w", err)
	}

	appConfigDir := filepath.Join(configDir, "mcp-creator")
	err = os.MkdirAll(appConfigDir, 0755) // if not already existing
	if err != nil {
		return fmt.Errorf("could not create config folder: %w", err)
	}

	return nil
}
