package backend

import (
	"context"
	"fmt"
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
		fmt.Printf("Project %s status changed to %v\n", UUID, status)
	}
	if err := b.projectManager.LoadFromDisk(); err != nil {
		return fmt.Errorf("initialize project manager: %w", err)
	}
	go b.startRuntimeAndProjects()

	return nil
}

func (b *Backend) startRuntimeAndProjects() {
	onnxUpdate := b.createProgressUpdate("ONNX Runtime", "Starting...")
	err := mcpServer.OnnxStartup(func(status, message string, progress float32) {
		switch status { // ignore complete status
		case "start":
			onnxUpdate.update(ProgressStatus.Start, message, 0)

		case "progress":
			onnxUpdate.update(ProgressStatus.Progress, message, progress)

		case "error":
			onnxUpdate.update(ProgressStatus.Error, message, 0)
		}
	})
	if err != nil {
		b.showInfoDialog(err.Error())
		return
	}

	onnxUpdate.update(ProgressStatus.Complete, "ONNX Runtime started", 1)

	if failures := b.projectManager.StartAllProjects(); len(failures) > 0 {
		errorText := "Error starting saved projects: \n"
		for _, failure := range failures {
			errorText += fmt.Sprintf("  %s\n", failure)
		}
		fmt.Print(errorText)
		b.showInfoDialog(errorText)
	}
}

func (b *Backend) ServiceShutdown() {
	if b.projectManager == nil {
		return
	}
	if result := b.projectManager.StopAllProjects(); result.IsErr {
		fmt.Printf("Error stopping projects during shutdown: %s\n", result.Message)
	}
}
