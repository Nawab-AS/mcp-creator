package projects

import (
	"mcp-creator/utils/network"
	"os"
	"path/filepath"
)

// Model is both the persisted model registry entry and the shape exposed to
// the frontend. IsDownloading/IsDeleting are runtime-only state and are reset
// on load and never written to models.json.
type Model struct {
	Name          string      `json:"name"`
	Description   string      `json:"description"`
	Installed     bool        `json:"installed"`
	IsDownloading bool        `json:"IsDownloading"`
	IsDeleting    bool        `json:"IsDeleting"`
	SizeMB        float32     `json:"size_mb"`
	Params        int         `json:"params"`
	Downloads     [][2]string `json:"downloads"`
}

var DefaultModels = []Model{ // saves to disk on first run
	{
		Name:        "MiniLM-L3-v2 (quantized)",
		Description: "The golden standard for most use cases. Outstanding efficiency for standard English text.",
		SizeMB:      18.21,
		Params:      17_400_000,
		Downloads: [][2]string{
			{"model.onnx", "https://huggingface.co/Xenova/paraphrase-MiniLM-L3-v2/resolve/main/onnx/model_quantized.onnx"},
			{"tokenizer.json", "https://huggingface.co/Xenova/paraphrase-MiniLM-L3-v2/resolve/main/tokenizer.json"},
		},
	},
	{
		Name:        "mxbai-embed-xsmall-v1 (quantized)",
		Description: "A compact, efficient embedding model for semantic search with low resource usage.",
		SizeMB:      25.11,
		Params:      24_100_000,
		Downloads: [][2]string{
			{"model.onnx", "https://huggingface.co/mixedbread-ai/mxbai-embed-xsmall-v1/resolve/main/onnx/model_quantized.onnx"},
			{"tokenizer.json", "https://huggingface.co/mixedbread-ai/mxbai-embed-xsmall-v1/resolve/main/tokenizer.json"},
		},
	},
	{
		Name:        "Snowflake-arctic-embed-xs (quantized)",
		Description: "Top-tier accuracy for complex documents. Specifically engineered to understand deep topics from lengthy files while maintaining a tiny footprint.",
		SizeMB:      23.71,
		Params:      22_600_000,
		Downloads: [][2]string{
			{"model.onnx", "https://huggingface.co/Snowflake/snowflake-arctic-embed-xs/resolve/main/onnx/model_quantized.onnx"},
			{"tokenizer.json", "https://huggingface.co/Snowflake/snowflake-arctic-embed-xs/resolve/main/tokenizer.json"},
		},
	},
}

func cloneModels(models []Model) []Model {
	clones := make([]Model, len(models))
	for i, model := range models {
		model.Downloads = append([][2]string(nil), model.Downloads...)
		clones[i] = model
	}
	return clones
}

func (pm *ProjectManager) isModelAvailable(name string) bool {
	lock := pm.stateLock()
	defer lock.Unlock()
	return pm.isModelAvailableLocked(name)
}

func (pm *ProjectManager) isModelAvailableLocked(name string) bool { // stateLock must be held
	for _, model := range pm.models {
		if model.Name == name && model.Installed {
			return true
		}
	}
	return false
}

// GetModelsSnapshot returns a deep-enough copy of the model registry for
// concurrent readers. Callers can safely read it without holding locks.
func (pm *ProjectManager) GetModelsSnapshot() []Model {
	lock := pm.stateLock()
	defer lock.Unlock()
	return cloneModels(pm.models)
}

func (pm *ProjectManager) updateModel(name string, update func(*Model)) bool {
	lock := pm.stateLock()
	defer lock.Unlock()
	for i := range pm.models {
		if pm.models[i].Name == name {
			update(&pm.models[i])
			return true
		}
	}
	return false
}

// persistModels writes only persistent model fields; transient operation flags
// must not survive a restart.
func (pm *ProjectManager) persistModels() {
	lock := pm.stateLock()
	models := cloneModels(pm.models)
	lock.Unlock()
	for i := range models {
		models[i].IsDownloading = false
		models[i].IsDeleting = false
	}
	pm.Files.WriteStructToFile(models, "models.json")
}

func (pm *ProjectManager) modelSnapshot(name string) (Model, bool) {
	lock := pm.stateLock()
	defer lock.Unlock()
	for i := range pm.models {
		if pm.models[i].Name == name {
			model := pm.models[i]
			model.Downloads = append([][2]string(nil), model.Downloads...)
			return model, true
		}
	}
	return Model{}, false
}

func (pm *ProjectManager) DownloadModel(name string, onProgress func(float32)) network.Response {
	modelsOpLock := pm.modelsOpLock()
	defer modelsOpLock.Unlock()

	model, found := pm.modelSnapshot(name)
	if !found {
		return network.NewResponse(true, "Model not found")
	}
	if model.Installed {
		return network.NewResponse(false, "Model already installed")
	}

	pm.updateModel(name, func(m *Model) { m.IsDownloading = true })
	defer pm.updateModel(name, func(m *Model) { m.IsDownloading = false })

	downloadPath := pm.Files.ModelStorageDirectory(name)
	if err := os.MkdirAll(downloadPath, pm.Files.GetPermissions("dir", false)); err != nil {
		return network.NewResponse(true, "Error creating model directory: "+err.Error())
	}

	downloads := make([][2]string, 0, len(model.Downloads))
	for _, download := range model.Downloads {
		downloads = append(downloads, [2]string{
			download[1],
			filepath.Join(downloadPath, download[0]),
		})
	}

	if err := pm.Files.DownloadFile(downloads, onProgress); err != nil {
		return network.NewResponse(true, "Error downloading model: "+err.Error())
	}
	pm.updateModel(name, func(m *Model) { m.Installed = true })
	pm.persistModels()
	return network.NewResponse(false, "Model downloaded successfully")
}

func (pm *ProjectManager) DeleteModel(name string) network.Response {
	// Keep project model assignments and model deletion mutually exclusive:
	// CreateProject/ModifyProject hold the manager op lock, then the model op
	// lock is taken here.
	opLock := pm.opLock()
	defer opLock.Unlock()
	modelsOpLock := pm.modelsOpLock()
	defer modelsOpLock.Unlock()

	model, found := pm.modelSnapshot(name)
	if !found {
		return network.NewResponse(true, "Model not found")
	}
	if !model.Installed {
		return network.NewResponse(false, "Model has not been installed")
	}

	for _, project := range pm.projectPointers() {
		if project.stateSnapshot().Model == name {
			return network.NewResponse(true, "Model is in use by a project")
		}
	}

	pm.updateModel(name, func(m *Model) { m.IsDeleting = true })
	defer pm.updateModel(name, func(m *Model) { m.IsDeleting = false })

	if err := os.RemoveAll(pm.Files.ModelStorageDirectory(name)); err != nil {
		return network.NewResponse(true, "Error deleting model: "+err.Error())
	}
	pm.updateModel(name, func(m *Model) { m.Installed = false })
	pm.persistModels()
	return network.NewResponse(false, "Model deleted successfully")
}

func (pm *ProjectManager) resetTransientModelFlagsLocked() { // stateLock must be held
	for i := range pm.models {
		pm.models[i].IsDownloading = false
		pm.models[i].IsDeleting = false
	}
}
