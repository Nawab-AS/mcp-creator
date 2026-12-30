package backend

import (
	"fmt"
	engine "mcp-creator/engine/projects"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (b *Backend) CreateProject(name, path, model string, port int, LANPassword string) (string, Response) {
	projectUUID, err := b.projectManager.CreateProject(name, path, model, port, LANPassword)
	b.RequestSync()
	if err != nil {
		return "", respond(err, "")
	}
	b.ReindexProject(projectUUID)
	return projectUUID, NewResponse(false, "Project created successfully")
}

func (b *Backend) ModifyProject(UUID, attribute string, value any) Response {
	if attribute == "modelUsed" {
		attribute = "model"
	}
	res := respond(b.projectManager.ModifyProject(UUID, attribute, value), "modified successfully")
	b.RequestSync()
	return res
}

func (b *Backend) GetProjectLANPassword(UUID string) string {
	return b.projectManager.GetProjectLANPassword(UUID)
}

func (b *Backend) DeleteProject(UUID string) Response {
	res := respond(b.projectManager.DeleteProject(UUID), fmt.Sprintf("Deleted project `%s` successfully", b.projectManager.ProjectName(UUID)))
	b.RequestSync()
	return res
}

func (b *Backend) ReindexProject(UUID string) {
	indexUpdate := b.createProgressUpdate(b.projectManager.ProjectName(UUID), "Starting project indexing...")
	go func() {
		err := b.projectManager.ReindexProject(UUID, func(status, message string, progress float32) {
			switch status {
			case "start":
				indexUpdate.update(ProgressStatusStart, message, 0)
			case "progress":
				indexUpdate.update(ProgressStatusProgress, message, progress)
			case "complete":
				indexUpdate.update(ProgressStatusComplete, message, 1)
			case "error":
				indexUpdate.update(ProgressStatusError, message, 0)
			}
		})
		if err != nil {
			indexUpdate.update(ProgressStatusError, err.Error(), 0)
		}
		b.RequestSync()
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

func (b *Backend) GetProjectsSnapshot() []ProjectSummary {
	rawProjects := b.projectManager.GetProjectsSnapshot()
	result := make([]ProjectSummary, 0, len(rawProjects))
	for _, project := range rawProjects {
		result = append(result, ProjectSummary{
			ID:           project.UUID,
			Name:         project.Name,
			Path:         project.Path,
			Star:         project.Star,
			LastModified: time.Unix(0, project.LastModified).Format(time.RFC3339),
			StatusLabel:  frontendStatusLabel(project.Status),
			ModelUsed:    project.Model,
			Port:         project.Port,
			ExposedToLAN: project.IsExposedToLAN(),
		})
	}
	return result
}

func frontendStatusLabel(status engine.ProjectStatusType) string {
	for label, value := range engine.ProjectStatus {
		if value == status {
			return label
		}
	}
	return "Unknown"
}
