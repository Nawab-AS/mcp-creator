package projects

import (
	"fmt"
	"mcp-creator/utils/network"
	"os"
	"path/filepath"
)

type Model struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Installed   bool        `json:"installed"`
	SizeMB      float32     `json:"size_mb"`
	Params      int         `json:"params"`
	Downloads   [][2]string `json:"downloads"`
}

var DefaultModels = []Model{
	{
		Name:        "MiniLM-L3-v2 (quantized)",
		Description: "The golden standard for most use cases. Outstanding efficiency for standard English text.",
		Installed:   false,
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
		Installed:   false,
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
		Installed:   false,
		SizeMB:      23.71,
		Params:      22_600_000,

		Downloads: [][2]string{
			{"model.onnx", "https://huggingface.co/Snowflake/snowflake-arctic-embed-xs/resolve/main/onnx/model_quantized.onnx"},
			{"tokenizer.json", "https://huggingface.co/Snowflake/snowflake-arctic-embed-xs/resolve/main/tokenizer.json"},
		},
	},
}

func (pm *ProjectManager) isModelAvailable(name string) bool {
	for _, model := range pm.models {
		if model.Name == name && model.Installed {
			return true
		}
	}
	return false
}

func (pm *ProjectManager) GetModels() []Model {
	mutex := pm.Files.Mutex("projects-manager").Lock()
	defer mutex.Unlock()

	models := make([]Model, len(pm.models))
	copy(models, pm.models)
	return models
}

func (pm *ProjectManager) DownloadModel(name string, onProgress func(float32)) network.Response {
	mutex := pm.Files.Mutex("projects-manager").Lock()
	defer mutex.Unlock()

	modelIndex := -1
	for index := range pm.models {
		if pm.models[index].Name == name {
			modelIndex = index
			break
		}
	}

	if modelIndex == -1 {
		return network.NewResponse(true, "Model not found")
	} else if pm.models[modelIndex].Installed {
		return network.NewResponse(false, "Model already installed")
	}

	// set up the download path
	downloadPath := pm.Files.ModelStorageDirectory(name)
	if err := os.MkdirAll(downloadPath, pm.Files.GetPermissions("dir", false)); err != nil {
		return network.NewResponse(true, "Error creating model directory: "+err.Error())
	}
	var downloads [][2]string
	for _, download := range pm.models[modelIndex].Downloads {
		downloads = append(downloads, [2]string{
			download[1],
			filepath.Join(downloadPath, download[0]),
		})
	}

	if err := pm.Files.DownloadFile(downloads, onProgress); err != nil {
		return network.NewResponse(true, "Error downloading model: "+err.Error())
	}
	pm.models[modelIndex].Installed = true
	if err := pm.Files.WriteStructToFile(pm.models, "models.json"); err != nil {
		pm.models[modelIndex].Installed = false
		return network.NewResponse(true, fmt.Sprintf("Error saving model registry: %v", err))
	}
	return network.NewResponse(false, "Model downloaded successfully")
}

func (pm *ProjectManager) DeleteModel(name string) network.Response {
	mutex := pm.Files.Mutex("projects-manager").Lock()
	defer mutex.Unlock()

	modelIndex := -1
	for index := range pm.models {
		if pm.models[index].Name == name {
			modelIndex = index
			break
		}
	}

	if modelIndex == -1 {
		return network.NewResponse(true, "Model not found")

	} else if !pm.models[modelIndex].Installed {
		return network.NewResponse(true, "Model not installed")
	}

	// check if in use
	for _, project := range pm.Projects {
		if project.Model == name {
			return network.NewResponse(true, "Model is in use by a project")
		}
	}

	if err := os.RemoveAll(pm.Files.ModelStorageDirectory(name)); err != nil {
		return network.NewResponse(true, "Error deleting model: "+err.Error())
	}
	pm.models[modelIndex].Installed = false
	if err := pm.Files.WriteStructToFile(pm.models, "models.json"); err != nil {
		return network.NewResponse(true, fmt.Sprintf("Error saving model registry: %v", err))
	}
	return network.NewResponse(false, "Model deleted successfully")
}

func (pm *ProjectManager) RefreshModels() {
	if models, err := pm.Files.ReadStructFromFile[[]Model]("models.json"); err == nil {
		pm.models = models
	}
}
