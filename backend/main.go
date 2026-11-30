package backend

import (
	"context"
	"fmt"
	"log"
	"mcp-creator/utils/projects"
	mcpServer "mcp-creator/utils/projects/mcp-server"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type Backend struct {
	app            *application.App
	mainWindow     application.Window
	projectManager *projects.ProjectManager
}

func New(app *application.App) *Backend {
	return &Backend{app: app}
}

func (b *Backend) ServiceStartup(_ context.Context, _ application.ServiceOptions) error {
	b.registerCloseHandler()
	b.projectManager = projects.CreateProjectManager()
	b.projectManager.StatusChanged = func(UUID string, status mcpServer.StatusType) {
		b.app.Event.Emit("project-status", UUID, frontendStatus(status))
	}
	if err := b.projectManager.LoadFromDisk(); err != nil {
		return fmt.Errorf("initialize project manager: %w", err)
	}
	go b.startRuntimeAndProjects()

	return nil
}

func (b *Backend) startRuntimeAndProjects() {
	err := mcpServer.OnnxStartup(func(event, operation string, progress float32) {
		if event == "error" {
			b.emitProgressUpdate(operation, "ONNX Runtime", "Failed", 0, false, "ONNX Runtime setup failed")
			return
		}

		b.emitProgressUpdate(operation, "ONNX Runtime", progressStatus(operation, event), progress, event == "completed", "")
	})
	if err != nil {
		b.showInfoDialog(err.Error())
		return
	}

	if result := b.projectManager.StartAllProjects(); result.IsErr {
		log.Printf("start saved projects: %s", result.Message)
		b.showInfoDialog(result.Message)
	}
}

func (b *Backend) ServiceShutdown() {
	if b.projectManager == nil {
		return
	}
	if result := b.projectManager.StopAllProjects(); result.IsErr {
		log.Printf("stop projects during shutdown: %s", result.Message)
	}
}
