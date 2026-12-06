package backend

import (
	"time"

	projectUtils "mcp-creator/utils/projects"
)

type ProjectSummary struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Path         string `json:"path"`
	Star         bool   `json:"star"`
	LastModified string `json:"lastModified"`
	Status       int    `json:"status"`
	ModelUsed    string `json:"modelUsed"`
	Port         int    `json:"port"`
	LANStatus    string `json:"lanStatus"`
}

func (b *Backend) GetProjects() []ProjectSummary {
	if b.projectManager == nil {
		return []ProjectSummary{}
	}

	mutex := b.projectManager.Files.Mutex("projects-manager").Lock()
	defer mutex.Unlock()

	result := make([]ProjectSummary, 0, len(b.projectManager.Projects))
	for _, project := range b.projectManager.Projects {
		result = append(result, ProjectSummary{
			ID:           project.UUID,
			Name:         project.Name,
			Path:         project.Path,
			Star:         project.Star,
			LastModified: time.Unix(0, project.LastModified).Format(time.RFC3339),
			Status:       frontendStatus(project.CurrentStatus()),
			ModelUsed:    project.Model,
			Port:         project.Port,
			LANStatus:    projectLANStatus(project),
		})
	}
	return result
}

func projectLANStatus(project projectUtils.Project) string {
	return project.LANExposureStatus()
}

func (b *Backend) CopyToClipboard(text string) {
	b.app.Clipboard.SetText(text)
}
