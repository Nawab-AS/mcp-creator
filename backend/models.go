package backend

import (
	"fmt"
	projectUtils "mcp-creator/utils/projects"
)

func (b *Backend) GetModels() []projectUtils.Model {
	if b.projectManager == nil {
		return []projectUtils.Model{}
	}
	return b.projectManager.GetModels()
}

func (b *Backend) DownloadModel(name string) {
	modelUpdate := b.createProgressUpdate(fmt.Sprintf("%s", name), "Downloading...")
	modelUpdate.update(ProgressStatus.Start, "Downloading...", 0)
	go func() {
		modelUpdate.update(ProgressStatus.Progress, "Downloading...", 0)

		result := b.projectManager.DownloadModel(name, func(progress float32) {
			modelUpdate.update(ProgressStatus.Progress, "Downloading...", progress)
		})
		if result.IsErr {
			modelUpdate.update(ProgressStatus.Error, result.Message, 0)
			return
		}
		modelUpdate.update(ProgressStatus.Complete, result.Message, 1)
	}()
}

func (b *Backend) DeleteModel(name string) {
	modelUpdate := b.createProgressUpdate(fmt.Sprintf("%s", name), "Deleting...")
	modelUpdate.update(ProgressStatus.Start, "Deleting...", 0)
	go func() {
		result := b.projectManager.DeleteModel(name)
		if result.IsErr {
			modelUpdate.update(ProgressStatus.Error, result.Message, 0)
			return
		}
		modelUpdate.update(ProgressStatus.Complete, result.Message, 1)
	}()
}
