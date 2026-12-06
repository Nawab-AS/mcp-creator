package projects

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"mcp-creator/utils/network"
	mcpServer "mcp-creator/utils/projects/mcp-server"
	"strings"
	"uuid"
)

func (pm *ProjectManager) LoadFromDisk() error {
	mutex := pm.Files.Mutex("projects-manager").Lock()
	defer mutex.Unlock()

	if err := pm.Files.SyncStructToFile(&pm.Projects, "projects.json"); err != nil {
		return fmt.Errorf("load projects: %w", err)
	}

	// Load models (or create default models if the file doesn't exist)
	if len(pm.models) == 0 { // load default models (deep copy)
		data, err := json.Marshal(DefaultModels)
		if err == nil {
			_ = json.Unmarshal(data, &pm.models)
		}
	}

	if err := pm.Files.SyncStructToFile(&pm.models, "models.json"); err != nil {
		return fmt.Errorf("load models: %w", err)
	}

	for index := range pm.Projects {
		saved := pm.Projects[index]
		UUID := saved.UUID
		LANPassword := ""
		LANIssue := ""
		if saved.LAN_password != "" {
			if pm.LANCredentials == nil || !pm.LANCredentials.available() {
				LANIssue = "master-key-unavailable"
			} else if decrypted, err := pm.LANCredentials.decrypt(UUID, saved.LAN_password); err != nil || decrypted == "" {
				LANIssue = "could-not-decrypt"
				log.Printf("project %s LAN password could not be decrypted; binding to loopback: %v", UUID, err)
			} else {
				LANPassword = decrypted
			}
		}
		onStatusChange := func(oldStatus, newStatus mcpServer.StatusType) {
			pm.OnStatusChange(oldStatus, newStatus, UUID)
		}
		project, err := CreateProject(UUID, saved.Name, saved.Path, saved.Model, saved.Port, onStatusChange, pm.Files, saved.LAN_password, LANPassword)
		if err != nil {
			return fmt.Errorf("restore project %q: %w", saved.Name, err)
		}
		project.Star = saved.Star
		project.LastModified = saved.LastModified
		project.LANIssue = LANIssue
		pm.Projects[index] = *project
	}
	return nil
}

func (pm *ProjectManager) StartAllProjects() []string {
	failures := make([]string, 0)
	for _, project := range pm.Projects {
		if res := project.Start(); res.IsErr {
			failures = append(failures, fmt.Sprintf("error starting project %s: %s", project.UUID, res.Message))
		}
	}
	return failures
}

func (pm *ProjectManager) HasRunningProjects() bool {
	for i := range pm.Projects {
		status := pm.Projects[i].CurrentStatus()
		if status == mcpServer.Status.Online || status == mcpServer.Status.Starting {
			return true
		}
	}
	return false
}

func (pm *ProjectManager) StopAllProjects() network.Response {
	var failures []string
	for i := range pm.Projects {
		if res := pm.Projects[i].Stop(); res.IsErr {
			failures = append(failures, fmt.Sprintf("%s: %s", pm.Projects[i].Name, res.Message))
		}
	}
	if len(failures) > 0 {
		return network.NewResponse(true, "failed to stop projects: "+strings.Join(failures, "; "))
	}
	return network.NewResponse(false, "All projects stopped successfully")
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

func (pm *ProjectManager) GetAvailablePort() int {
	mutex := pm.Files.Mutex("projects-manager").Lock()
	defer mutex.Unlock()
	return pm.getAvailablePort()
}

func (pm *ProjectManager) ReindexProject(UUID string, onProgress func(string, string, float32)) network.Response {
	mutex := pm.Files.Mutex("projects-manager").Lock()
	defer mutex.Unlock()
	for i := range pm.Projects {
		if pm.Projects[i].UUID == UUID {
			return pm.Projects[i].Index(onProgress)
		}
	}
	return network.NewResponse(true, fmt.Sprintf("Project with UUID `%s` not found", UUID))
}

func (pm *ProjectManager) CreateProject(name, path, model string, port int, LANPassword string) network.Response {
	mutex := pm.Files.Mutex("projects-manager").Lock()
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
	encryptedLANPassword := ""
	if LANPassword != "" {
		if err := validateLANPassword(LANPassword); err != nil {
			return network.NewResponse(true, "LAN password: "+err.Error())
		}
		if pm.LANCredentials == nil || !pm.LANCredentials.available() {
			return network.NewResponse(true, "LAN password: master key unavailable")
		}
	}

	// finally create the project
	UUID := uuid.NewV4().String()
	if LANPassword != "" {
		var err error
		encryptedLANPassword, err = pm.LANCredentials.encrypt(UUID, LANPassword)
		if err != nil {
			return network.NewResponse(true, "LAN password: master key unavailable")
		}
	}
	onStatusChange := func(oldStatus mcpServer.StatusType, newStatus mcpServer.StatusType) {
		pm.OnStatusChange(oldStatus, newStatus, UUID)
	}
	newProject, err := CreateProject(UUID, name, path, model, port, onStatusChange, pm.Files, encryptedLANPassword, LANPassword)
	if err != nil {
		return network.NewResponse(true, fmt.Sprintf("error creating project %s: %s", name, err.Error()))
	}

	pm.Projects = append(pm.Projects, *newProject)
	if err := pm.Files.WriteStructToFile(pm.Projects, "projects.json"); err != nil {
		pm.Projects = pm.Projects[:len(pm.Projects)-1]
		return network.NewResponse(true, fmt.Sprintf("error saving project %s: %v", name, err))
	}

	if res := newProject.FilesModified(); res.IsErr {
		if res := newProject.Index(nil); res.IsErr {
			return network.NewResponse(true, fmt.Sprintf("error indexing project %s: %s", name, res.Message))
		}
	}

	if res := newProject.Start(); res.IsErr {
		return network.NewResponse(true, fmt.Sprintf("error starting project %s: %s", name, res.Message))
	}

	return network.NewResponse(false, "Project created successfully")
}

func (pm *ProjectManager) OnStatusChange(oldStatus mcpServer.StatusType, newStatus mcpServer.StatusType, UUID string) {
	if pm.StatusChanged != nil {
		pm.StatusChanged(UUID, newStatus)
		return
	}
	fmt.Println("Status change for project", UUID, ":", oldStatus, "->", newStatus)
}

func requireType[T int | float64 | string | bool](val any) bool {
	_, ok := val.(T)
	return ok
}

func (pm *ProjectManager) ModifyProject(UUID string, attribute string, value any) network.Response {
	mutex := pm.Files.Mutex("projects-manager").Lock()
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
	if attribute == "LANPassword" && requireType[string](value) {
		return pm.modifyProjectLANPassword(project, value.(string), specifyUUID)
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
	} else if requireType[bool](value) && attribute == "star" {
		project.Star = value.(bool)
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

func (pm *ProjectManager) modifyProjectLANPassword(project *Project, password string, specifyUUID func(network.Response) network.Response) network.Response {
	encrypted := ""
	if password != "" {
		if err := validateLANPassword(password); err != nil {
			return specifyUUID(network.NewResponse(true, "LAN password: "+err.Error()))
		}
		if pm.LANCredentials == nil || !pm.LANCredentials.available() {
			return specifyUUID(network.NewResponse(true, "LAN password: master key unavailable"))
		}
		var err error
		encrypted, err = pm.LANCredentials.encrypt(project.UUID, password)
		if err != nil {
			return specifyUUID(network.NewResponse(true, "LAN password: master key unavailable"))
		}
	}

	oldEncrypted, oldPassword := project.LAN_password, project.LANPassword
	if res := project.ModifyLANPassword(encrypted, password); res.IsErr {
		return specifyUUID(res)
	}
	if err := pm.Files.WriteStructToFile(pm.Projects, "projects.json"); err != nil {
		rollback := project.ModifyLANPassword(oldEncrypted, oldPassword)
		message := fmt.Sprintf("error saving LAN settings: %v", err)
		if rollback.IsErr {
			message += "; " + rollback.Message
		}
		return specifyUUID(network.NewResponse(true, message))
	}
	return specifyUUID(network.NewResponse(false, "LAN settings updated successfully"))
}

func (pm *ProjectManager) GetProjectLANPassword(UUID string) string {
	mutex := pm.Files.Mutex("projects-manager").Lock()
	defer mutex.Unlock()
	for i := range pm.Projects {
		if pm.Projects[i].UUID == UUID {
			return pm.Projects[i].LANPassword
		}
	}
	return ""
}

func (pm *ProjectManager) DeleteProject(UUID string) network.Response {
	mutex := pm.Files.Mutex("projects-manager").Lock()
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

func (pm *ProjectManager) StartProject(UUID string) network.Response {
	for _, project := range pm.Projects {
		if project.UUID == UUID {
			return project.Start()
		}
	}
	return network.NewResponse(true, fmt.Sprintf("Project with UUID `%s` not found", UUID))
}

func (pm *ProjectManager) StopProject(UUID string) network.Response {
	for _, project := range pm.Projects {
		if project.UUID == UUID {
			return project.Stop()
		}
	}
	return network.NewResponse(true, fmt.Sprintf("Project with UUID `%s` not found", UUID))
}
