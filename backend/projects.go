package backend

import (
	"mcp-creator/utils/network"
	mcpServer "mcp-creator/utils/projects/mcp-server"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type ActionResponse struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
}

func (b *Backend) CreateProject(name, path, model string, port int, LANPassword string) ActionResponse {
	return responseFrom(b.projectManager.CreateProject(name, path, model, port, LANPassword), 201)
}

func (b *Backend) ModifyProject(UUID, attribute string, value any) ActionResponse {
	if attribute == "modelUsed" {
		attribute = "model"
	}
	return responseFrom(b.projectManager.ModifyProject(UUID, attribute, value), 200)
}

func (b *Backend) GetProjectLANPassword(UUID string) string {
	if b.projectManager == nil {
		return ""
	}
	return b.projectManager.GetProjectLANPassword(UUID)
}

func (b *Backend) DeleteProject(UUID string) ActionResponse {
	return responseFrom(b.projectManager.DeleteProject(UUID), 200)
}

func (b *Backend) ReindexProject(UUID string) {
	name := UUID
	for _, project := range b.projectManager.Projects {
		if project.UUID == UUID {
			name = project.Name
			break
		}
	}
	indexUpdate := b.createProgressUpdate(name, "Starting project indexing...")
	go func() {
		reportedError := false
		result := b.projectManager.ReindexProject(UUID, func(status, message string, progress float32) {
			switch status {
			case "start":
				indexUpdate.update(ProgressStatus.Start, message, 0)
			case "progress":
				indexUpdate.update(ProgressStatus.Progress, message, progress)
			case "complete":
				indexUpdate.update(ProgressStatus.Complete, message, 1)
			case "error":
				indexUpdate.update(ProgressStatus.Error, message, 0)
				reportedError = true
			}
		})
		if result.IsErr && !reportedError {
			indexUpdate.update(ProgressStatus.Error, result.Message, 0)
		}
	}()
}

func (b *Backend) GetAvailablePort() int {
	return b.projectManager.GetAvailablePort()
}

func (b *Backend) SelectDirDialog(title string) string {
	directory, err := b.app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                title,
		CanChooseDirectories: true,
		CanChooseFiles:       false,
	}).PromptForSingleSelection()
	if err != nil {
		return ""
	}
	return directory
}

func responseFrom(result network.Response, successCode int) ActionResponse {
	if result.IsErr {
		return ActionResponse{StatusCode: 400, Message: result.Message}
	}
	return ActionResponse{StatusCode: successCode, Message: result.Message}
}

func frontendStatus(status mcpServer.StatusType) int {
	switch status {
	case mcpServer.Status.Online:
		return 0
	case mcpServer.Status.Offline:
		return 1
	case mcpServer.Status.Starting:
		return 2
	case mcpServer.Status.Stopping:
		return 3
	default:
		return 4
	}
}
