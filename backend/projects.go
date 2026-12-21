package backend

import (
	"mcp-creator/utils/network"
	mcpServer "mcp-creator/utils/projects/mcp-server"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (b *Backend) CreateProject(name, path, model string, port int, LANPassword string) network.Response {
	return b.projectManager.CreateProject(name, path, model, port, LANPassword)
}

func (b *Backend) ModifyProject(UUID, attribute string, value any) network.Response {
	if attribute == "modelUsed" {
		attribute = "model"
	}
	return b.projectManager.ModifyProject(UUID, attribute, value)
}

func (b *Backend) GetProjectLANPassword(UUID string) string {
	if b.projectManager == nil {
		return ""
	}
	return b.projectManager.GetProjectLANPassword(UUID)
}

func (b *Backend) DeleteProject(UUID string) network.Response {
	return b.projectManager.DeleteProject(UUID)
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

func frontendStatus(status mcpServer.StatusType) int {
	return int(status)
}
