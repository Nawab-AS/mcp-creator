package backend

import (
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
		modelUpdate := b.createProgressUpdate(name)

		modelUpdate.RequestSync()
		err := b.projectManager.DownloadModel(name, func(progress float32) {
			modelUpdate.update(engine.PhaseProgress, "Downloading...", progress, modelUpdate.UUID)
		})
		if err != nil {
			modelUpdate.update(engine.PhaseError, err.Error(), 0, SYNC)
			return
		}
		modelUpdate.update(engine.PhaseComplete, "Model downloaded successfully", 1, SYNC)
	}()
}

func (b *Backend) DeleteModel(name string) {
	go func() {
		modelUpdate := b.createProgressUpdate(name)
		err := b.projectManager.DeleteModel(name)
		modelUpdate.RequestSync()
		if err != nil {
			modelUpdate.update(engine.PhaseError, err.Error(), 0, SYNC)
			return
		}
		modelUpdate.update(engine.PhaseComplete, "Model deleted successfully", 1, SYNC)
	}()
}
