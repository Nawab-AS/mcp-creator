package backend

import projectUtils "mcp-creator/utils/projects"

func (b *Backend) GetModels() []projectUtils.Model {
	if b.projectManager == nil {
		return []projectUtils.Model{}
	}
	return b.projectManager.GetModels()
}

func (b *Backend) DownloadModel(name string) {
	b.emitProgressUpdate("model-download", name, progressStatus("model-download", "started"), 0, false, "")
	go func() {
		result := b.projectManager.DownloadModel(name, func(progress float32) {
			b.emitProgressUpdate("model-download", name, progressStatus("model-download", "progress"), progress/100, false, "")
		})
		if result.IsErr {
			b.emitProgressUpdate("model-download", name, "Failed", 0, false, result.Message)
			return
		}
		b.emitProgressUpdate("model-download", name, progressStatus("model-download", "complete"), 1, true, "")
	}()
}

func (b *Backend) DeleteModel(name string) {
	b.emitProgressUpdate("model-delete", name, progressStatus("model-delete", "started"), 0, false, "")
	go func() {
		result := b.projectManager.DeleteModel(name)
		if result.IsErr {
			b.emitProgressUpdate("model-delete", name, "Failed", 0, false, result.Message)
			return
		}
		b.emitProgressUpdate("model-delete", name, progressStatus("model-delete", "complete"), 1, true, "")
	}()
}
