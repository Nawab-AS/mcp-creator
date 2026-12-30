package backend

import (
	"fmt"
	engine "mcp-creator/engine/projects"
)

type Model engine.Model

func (b *Backend) GetModelsSnapshot() []Model {
	// convert engine.Model to backend.Model
	raw := b.projectManager.GetModelsSnapshot()
	models := make([]Model, len(raw))
	for i, m := range raw {
		models[i] = Model(m)
	}
	return models
}

// DownloadModel starts the download of a model and emits progress updates to the frontend
func (b *Backend) DownloadModel(name string) {
	go func() {
		modelUpdate := b.createProgressUpdate(fmt.Sprintf("%s", name), "Downloading...")
		modelUpdate.update(ProgressStatusProgress, "Downloading...", 0)

		b.RequestSync()
		err := b.projectManager.DownloadModel(name, func(progress float32) {
			modelUpdate.update(ProgressStatusProgress, "Downloading...", progress)
			b.RequestSync(modelUpdate.UUID)
		})
		b.RequestSync()
		if err != nil {
			modelUpdate.update(ProgressStatusError, err.Error(), 0)
			return
		}
		modelUpdate.update(ProgressStatusComplete, "Model downloaded successfully", 1)
	}()
}

func (b *Backend) DeleteModel(name string) {
	go func() {
		modelUpdate := b.createProgressUpdate(fmt.Sprintf("%s", name), "Deleting...")
		modelUpdate.update(ProgressStatusStart, "Deleting...", 0)
		err := b.projectManager.DeleteModel(name)
		b.RequestSync()
		if err != nil {
			modelUpdate.update(ProgressStatusError, err.Error(), 0)
			return
		}
		modelUpdate.update(ProgressStatusComplete, "Model deleted successfully", 1)
	}()
}
