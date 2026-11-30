package backend

import "time"

type ProjectSummary struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Path         string `json:"path"`
	Star         bool   `json:"star"`
	LastModified string `json:"lastModified"`
	Status       int    `json:"status"`
	ModelUsed    string `json:"modelUsed"`
	Port         int    `json:"port"`
}

func (b *Backend) GetProjects() []ProjectSummary {
	if b.projectManager == nil {
		return []ProjectSummary{}
	}

	result := make([]ProjectSummary, 0, len(b.projectManager.Projects))
	for _, project := range b.projectManager.Projects {
		result = append(result, ProjectSummary{
			ID:           project.UUID,
			Name:         project.Name,
			Path:         project.Path,
			Star:         project.Star,
			LastModified: time.Unix(0, project.LastModified).Format(time.RFC3339),
			Status:       frontendStatus(project.Status),
			ModelUsed:    project.Model,
			Port:         project.Port,
		})
	}
	return result
}

func (b *Backend) CopyToClipboard(text string) {
	b.app.Clipboard.SetText(text)
}
