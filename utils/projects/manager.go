package projects

import (
	"encoding/json"
	"fmt"
	"math"
	"mcp-creator/utils/network"
	mcpServer "mcp-creator/utils/projects/mcp-server"
	"uuid"
)

func (pm *ProjectManager) Init() {
	pm.LoadFromFiles()
}

func (pm *ProjectManager) LoadFromFiles() {
	mutex := pm.Files.Mutex("projects-manager")
	defer mutex.Unlock()

	// Load projects (or create default projects if the file doesn't exist)
	pm.Files.SyncStructToFile(&pm.Projects, "projects.json")

	// Load models (or create default models if the file doesn't exist)
	if len(pm.models) == 0 { // load default models (deep copy)
		data, err := json.Marshal(DefaultModels)
		if err == nil {
			_ = json.Unmarshal(data, &pm.models)
		}
	}

	pm.Files.SyncStructToFile(&pm.models, "models.json")
}

func (pm *ProjectManager) getAvailablePort() int {
	for range 1000 {
		candidatePort := network.GetAvailablePort()
		available := true
		for _, p := range pm.Projects {
			if p.Port == candidatePort {
				available = false
				break
			}
		}
		if available {
			return candidatePort
		}
	}
	return -1
}

func (pm *ProjectManager) CreateProject(name, path, model string, port int) network.Response {
	mutex := pm.Files.Mutex("projects-manager")
	defer mutex.Unlock()

	if port == -1 {
		port = pm.getAvailablePort()
		if port == -1 {
			return network.NewResponse(true, "port: no available ports")
		}
	}

	if res := pm.validateProjectName(name); res.IsErr {
		return res

	} else if res := pm.validateProjectPath(path); res.IsErr {
		return res

	} else if available := pm.isModelAvailable(model); !available {
		return network.NewResponse(true, "model: not available")

	} else if res := pm.isPortAvailable(port); res.IsErr {
		return res
	}

	// finally create the project
	UUID := uuid.NewV4().String()
	onStatusChange := func(oldStatus mcpServer.StatusType, newStatus mcpServer.StatusType) {
		pm.OnStatusChange(oldStatus, newStatus, UUID)
	}
	newProject, err := CreateProject(UUID, name, path, model, port, onStatusChange, pm.Files)
	if err != nil {
		return network.NewResponse(true, fmt.Sprintf("error creating project %s: %s", name, err.Error()))
	}

	pm.Projects = append(pm.Projects, *newProject)
	pm.Files.WriteStructToFile(pm.Projects, "projects.json")

	if res := newProject.FilesModified(); res.IsErr {
		if res := newProject.Index(); res.IsErr {
			return network.NewResponse(true, fmt.Sprintf("error indexing project %s: %s", name, res.Message))
		}
	}

	if res := newProject.Start(); res.IsErr {
		return network.NewResponse(true, fmt.Sprintf("error starting project %s: %s", name, res.Message))
	}

	return network.NewResponse(false, "Project created successfully")
}

func (pm *ProjectManager) OnStatusChange(oldStatus mcpServer.StatusType, newStatus mcpServer.StatusType, UUID string) {
	// TODO: Handle status changes for the project with the given UUID
	fmt.Println("Status change for project", UUID, ":", oldStatus, "->", newStatus)
}

func requireType[T int | float64 | string | bool](val any) bool {
	_, ok := val.(T)
	return ok
}

func (pm *ProjectManager) ModifyProject(UUID string, attribute string, value any) network.Response {
	mutex := pm.Files.Mutex("projects-manager")
	defer mutex.Unlock()

	// get pointer to Project with UUID
	var projectCandidate *Project
	for i := range pm.Projects {
		if pm.Projects[i].UUID == UUID {
			projectCandidate = &pm.Projects[i]
			break
		}
	}

	if projectCandidate == nil {
		return network.NewResponse(true, fmt.Sprintf("Project with UUID `%s`: Project not found", UUID))
	}
	project := projectCandidate

	specifyUUID := func(res network.Response) network.Response {
		return network.NewResponse(res.IsErr, fmt.Sprintf("Project with UUID `%s`: %s", project.UUID, res.Message))
	}

	success := false
	if requireType[string](value) {
		if attribute == "name" {
			if res := pm.validateProjectName(value.(string), project.UUID); res.IsErr {
				return specifyUUID(res)
			} else if res := project.ModifyName(value.(string)); res.IsErr {
				return specifyUUID(res)
			}
			success = true

			// } else if attribute == "path" {
			// 	if res := pm.validateProjectPath(value.(string)); res.IsErr {
			// 		return specifyUUID(res)
			// 	} else if res := project.ModifyPath(value.(string)); res.IsErr {
			// 		return specifyUUID(res)
			// 	}
			// 	sucess = true

		} else if attribute == "model" {
			if available := pm.isModelAvailable(value.(string)); !available {
				return specifyUUID(network.NewResponse(true, fmt.Sprintf("model `%s` is not available", value.(string))))
			} else if res := project.ModifyModel(value.(string)); res.IsErr {
				return specifyUUID(res)
			}
			success = true
		}

	} else if attribute == "port" {
		var port int
		switch number := value.(type) {
		case int:
			port = number
		case float64:
			if math.IsNaN(number) || math.IsInf(number, 0) || math.Trunc(number) != number || number < float64(network.MinPort) || number > float64(network.MaxPort) {
				return specifyUUID(network.NewResponse(true, "port: must be an integer within the valid port range"))
			}
			port = int(number)
		default:
			return specifyUUID(network.NewResponse(true, "port: must be a number"))
		}

		if port != project.Port {
			if res := pm.isPortAvailable(port, project.UUID); res.IsErr {
				return specifyUUID(res)
			}
		}
		if res := project.ModifyPort(port); res.IsErr {
			return specifyUUID(res)
		}
		success = true
	}

	if success == false {
		return specifyUUID(network.NewResponse(true, "project attribute not found"))
	}

	if err := pm.Files.WriteStructToFile(pm.Projects, "projects.json"); err != nil {
		return specifyUUID(network.NewResponse(true, fmt.Sprintf("error saving projects: %v", err)))
	}
	return specifyUUID(network.NewResponse(false, "modified successfully"))
}

func (pm *ProjectManager) DeleteProject(UUID string) network.Response {
	mutex := pm.Files.Mutex("projects-manager")
	defer mutex.Unlock()

	// get pointer to Project with UUID
	var projectCandidate *Project
	for i := range pm.Projects {
		if pm.Projects[i].UUID == UUID {
			projectCandidate = &pm.Projects[i]
			break
		}
	}

	if projectCandidate == nil {
		return network.NewResponse(true, fmt.Sprintf("Project with UUID `%s` not found", UUID))
	}
	project := projectCandidate
	projectName := project.Name

	if res := project.Delete(); res.IsErr {
		return network.NewResponse(true, fmt.Sprintf("Error deleting project: %s", res.Message))
	}

	// Remove the project from the slice
	for i, p := range pm.Projects {
		if p.UUID == UUID {
			pm.Projects = append(pm.Projects[:i], pm.Projects[i+1:]...)
			break
		}
	}

	if err := pm.Files.WriteStructToFile(pm.Projects, "projects.json"); err != nil {
		return network.NewResponse(true, fmt.Sprintf("Error writing projects to projects.json: %s", err.Error()))
	}

	return network.NewResponse(false, fmt.Sprintf("Deleted project `%s` successfully", projectName))
}
