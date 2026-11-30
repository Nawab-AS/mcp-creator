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

func (b *Backend) CreateProject(name, path, model string, port int) ActionResponse {
	return responseFrom(b.projectManager.CreateProject(name, path, model, port), 201)
}

func (b *Backend) ModifyProject(UUID, attribute string, value any) ActionResponse {
	if attribute == "modelUsed" {
		attribute = "model"
	}
	return responseFrom(b.projectManager.ModifyProject(UUID, attribute, value), 200)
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
	b.emitProgressUpdate("project-index", name, progressStatus("project-index", "started"), 0, false, "")
	go func() {
		result := b.projectManager.ReindexProject(UUID)
		if result.IsErr {
			b.emitProgressUpdate("project-index", name, "Failed", 0, false, result.Message)
			return
		}
		b.emitProgressUpdate("project-index", name, progressStatus("project-index", "complete"), 1, true, "")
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
