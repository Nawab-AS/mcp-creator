package projects

import (
	"fmt"
	"log"
	"mcp-creator/utils/network"
	mcpServer "mcp-creator/utils/projects/mcp-server"
	"strings"
	"uuid"
)

// --- persistence ---

func (pm *ProjectManager) loadFromDiskLocked() error { // stateLock must be held
	if err := pm.Files.LoadOrInitStructToFile(&pm.models, "models.json"); err != nil {
		return fmt.Errorf("load models: %w", err)
	}
	pm.resetTransientModelFlagsLocked()

	var records []projectRecord
	if err := pm.Files.LoadOrInitStructToFile(&records, "projects.json"); err != nil {
		return fmt.Errorf("load projects: %w", err)
	}

	projects := make([]*project, 0, len(records))
	for _, saved := range records {
		lanPassword := ""
		if saved.EncryptedLANPassword != "" {
			decrypted, err := pm.LANCredentials.decrypt(saved.UUID, saved.EncryptedLANPassword)
			if err != nil || decrypted == "" {
				log.Printf("project %s LAN password could not be decrypted; binding to loopback: %v", saved.UUID, err)
			} else {
				lanPassword = decrypted
			}
		}

		project, err := newProject(projectConfig{
			UUID:                 saved.UUID,
			Name:                 saved.Name,
			Path:                 saved.Path,
			Model:                saved.Model,
			Port:                 saved.Port,
			Star:                 saved.Star,
			LastModified:         saved.LastModified,
			EncryptedLANPassword: saved.EncryptedLANPassword,
			LANPassword:          lanPassword,
		}, pm.Files, pm.statusChangeHandler(saved.UUID))
		if err != nil {
			return fmt.Errorf("restore project %q: %w", saved.Name, err)
		}
		projects = append(projects, project)
	}

	pm.projects = projects
	return nil
}

func (pm *ProjectManager) LoadFromDisk() error {
	lock := pm.stateLock()
	defer lock.Unlock()
	return pm.loadFromDiskLocked()
}

func (pm *ProjectManager) persistProjectsLocked() { // stateLock must be held
	records := make([]projectRecord, 0, len(pm.projects))
	for _, project := range pm.projects {
		records = append(records, project.record())
	}
	pm.Files.WriteStructToFile(records, "projects.json")
}

// --- lookups ---

func (pm *ProjectManager) projectPointers() []*project {
	lock := pm.stateLock()
	defer lock.Unlock()
	projects := make([]*project, len(pm.projects))
	copy(projects, pm.projects)
	return projects
}

func (pm *ProjectManager) findProjectLocked(UUID string) *project { // stateLock must be held
	for _, project := range pm.projects {
		if project.UUID == UUID {
			return project
		}
	}
	return nil
}

func (pm *ProjectManager) statusChangeHandler(UUID string) func(mcpServer.StatusType, mcpServer.StatusType) {
	return func(oldStatus, newStatus mcpServer.StatusType) {
		if pm.StatusChanged != nil {
			pm.StatusChanged(UUID, newStatus)
		}
	}
}

// --- lifecycle ---

func (pm *ProjectManager) StartAllProjects() []string {
	failures := make([]string, 0)
	for _, project := range pm.projectPointers() {
		if res := project.start(); res.IsErr {
			failures = append(failures, fmt.Sprintf("error starting project %s: %s", project.UUID, res.Message))
		}
	}
	return failures
}

func (pm *ProjectManager) HasRunningProjects() bool {
	for _, project := range pm.projectPointers() {
		status := project.stateSnapshot().Status
		if status == mcpServer.Status.Online || status == mcpServer.Status.Starting {
			return true
		}
	}
	return false
}

func (pm *ProjectManager) StopAllProjects() network.Response {
	var failures []string
	for _, project := range pm.projectPointers() {
		if res := project.stop(); res.IsErr {
			failures = append(failures, fmt.Sprintf("%s: %s", project.name(), res.Message))
		}
	}
	if len(failures) > 0 {
		return network.NewResponse(true, "failed to stop projects: "+strings.Join(failures, "; "))
	}
	return network.NewResponse(false, "All projects stopped successfully")
}

func (pm *ProjectManager) StartProject(UUID string) network.Response {
	lock := pm.stateLock()
	project := pm.findProjectLocked(UUID)
	lock.Unlock()
	if project == nil {
		return network.NewResponse(true, fmt.Sprintf("Project with UUID `%s` not found", UUID))
	}
	return project.start()
}

func (pm *ProjectManager) StopProject(UUID string) network.Response {
	lock := pm.stateLock()
	project := pm.findProjectLocked(UUID)
	lock.Unlock()
	if project == nil {
		return network.NewResponse(true, fmt.Sprintf("Project with UUID `%s` not found", UUID))
	}
	return project.stop()
}

// --- ports ---

func (pm *ProjectManager) getAvailablePortLocked() int { // stateLock must be held
	for range 1000 {
		candidatePort := network.GetAvailablePort()
		available := true
		for _, project := range pm.projects {
			if project.stateSnapshot().Port == candidatePort {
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
	lock := pm.stateLock()
	defer lock.Unlock()
	return pm.getAvailablePortLocked()
}

// --- indexing ---

func (pm *ProjectManager) ReindexProject(UUID string, onProgress func(string, string, float32)) network.Response {
	lock := pm.stateLock()
	project := pm.findProjectLocked(UUID)
	lock.Unlock()
	if project == nil {
		return network.NewResponse(true, fmt.Sprintf("Project with UUID `%s` not found", UUID))
	}
	return project.index(onProgress)
}

// --- creation ---

func (pm *ProjectManager) CreateProject(name, path, model string, port int, lanPassword string) (string, network.Response) {
	opLock := pm.opLock()
	defer opLock.Unlock()

	stateLock := pm.stateLock()

	if port == -1 {
		port = pm.getAvailablePortLocked()
		if port == -1 {
			stateLock.Unlock()
			return "", network.NewResponse(true, "port: no available ports")
		}
	}

	if res := pm.validateProjectNameLocked(name, ""); res.IsErr {
		stateLock.Unlock()
		return "", res
	} else if res := pm.validateProjectPathLocked(path, ""); res.IsErr {
		stateLock.Unlock()
		return "", res
	} else if !pm.isModelAvailableLocked(model) {
		stateLock.Unlock()
		return "", network.NewResponse(true, "model: not available")
	} else if res := pm.isPortAvailableLocked(port); res.IsErr {
		stateLock.Unlock()
		return "", res
	} else if lanPassword != "" {
		if err := validateLANPassword(lanPassword); err != nil {
			stateLock.Unlock()
			return "", network.NewResponse(true, "LAN password: "+err.Error())
		}
	}

	config := projectConfig{
		UUID:         uuid.NewV4().String(),
		Name:         name,
		Path:         path,
		Model:        model,
		Port:         port,
		LastModified: now(),
	}
	if lanPassword != "" {
		encrypted, err := pm.LANCredentials.encrypt(config.UUID, lanPassword)
		if err != nil {
			stateLock.Unlock()
			return "", network.NewResponse(true, "LAN password: master key unavailable")
		}
		config.EncryptedLANPassword = encrypted
		config.LANPassword = lanPassword
	}

	project, err := newProject(config, pm.Files, pm.statusChangeHandler(config.UUID))
	if err != nil {
		stateLock.Unlock()
		return "", network.NewResponse(true, fmt.Sprintf("error creating project %s: %s", name, err.Error()))
	}

	pm.projects = append(pm.projects, project)
	pm.persistProjectsLocked()
	stateLock.Unlock()

	// Start outside the state lock: server startup is slow and its status
	// callbacks only need the project's own locks. The op lock still
	// guarantees no other create/modify/delete runs concurrently.
	if res := project.start(); res.IsErr {
		return "", network.NewResponse(true, fmt.Sprintf("error starting project %s: %s", name, res.Message))
	}
	return project.UUID, network.NewResponse(false, "Project created successfully")
}

// --- reads ---

func (pm *ProjectManager) GetProjectsSnapshot() []ProjectSnapshot {
	projects := pm.projectPointers()
	snapshots := make([]ProjectSnapshot, 0, len(projects))
	for _, project := range projects {
		snapshots = append(snapshots, project.snapshot())
	}
	return snapshots
}

func (pm *ProjectManager) GetProjectLANPassword(UUID string) string {
	lock := pm.stateLock()
	project := pm.findProjectLocked(UUID)
	lock.Unlock()
	if project == nil {
		return ""
	}
	return project.lanPasswordValue()
}

// ProjectName returns the display name of the project with the given UUID, or
// the UUID itself when no such project exists.
func (pm *ProjectManager) ProjectName(UUID string) string {
	lock := pm.stateLock()
	project := pm.findProjectLocked(UUID)
	lock.Unlock()
	if project == nil {
		return UUID
	}
	return project.name()
}

// --- modification ---

func (pm *ProjectManager) ModifyProject(UUID string, attribute string, value any) network.Response {
	opLock := pm.opLock()
	defer opLock.Unlock()

	stateLock := pm.stateLock()
	project := pm.findProjectLocked(UUID)
	stateLock.Unlock()
	if project == nil {
		return network.NewResponse(true, fmt.Sprintf("Project with UUID `%s` not found", UUID))
	}

	specifyUUID := func(res network.Response) network.Response {
		return network.NewResponse(res.IsErr, fmt.Sprintf("Project with UUID `%s`: %s", UUID, res.Message))
	}

	var res network.Response
	switch attribute {
	case "name":
		newName, ok := value.(string)
		if !ok {
			return specifyUUID(network.NewResponse(true, "name: must be a string"))
		}
		stateLock := pm.stateLock()
		validation := pm.validateProjectNameLocked(newName, UUID)
		stateLock.Unlock()
		if validation.IsErr {
			return specifyUUID(validation)
		}
		res = project.modifyName(newName)

	case "model":
		newModel, ok := value.(string)
		if !ok {
			return specifyUUID(network.NewResponse(true, "model: must be a string"))
		}
		if !pm.isModelAvailable(newModel) {
			return specifyUUID(network.NewResponse(true, fmt.Sprintf("model `%s` is not available", newModel)))
		}
		res = project.modifyModel(newModel)

	case "port":
		newPort, ok := value.(int)
		if !ok {
			return specifyUUID(network.NewResponse(true, "port: must be an integer"))
		}
		stateLock := pm.stateLock()
		validation := pm.isPortAvailableLocked(newPort, UUID)
		stateLock.Unlock()
		if validation.IsErr {
			return specifyUUID(validation)
		}
		res = project.modifyPort(newPort)

	case "star":
		newStar, ok := value.(bool)
		if !ok {
			return specifyUUID(network.NewResponse(true, "star: must be a boolean"))
		}
		project.setStar(newStar)
		res = network.NewResponse(false, "modified successfully")

	case "LANPassword":
		newPassword, ok := value.(string)
		if !ok {
			return specifyUUID(network.NewResponse(true, "LAN password: must be a string"))
		}
		if newPassword != "" {
			if err := validateLANPassword(newPassword); err != nil {
				return specifyUUID(network.NewResponse(true, "LAN password: "+err.Error()))
			}
		}
		encrypted := ""
		if newPassword != "" {
			var err error
			encrypted, err = pm.LANCredentials.encrypt(UUID, newPassword)
			if err != nil {
				return specifyUUID(network.NewResponse(true, "LAN password: master key unavailable"))
			}
		}
		res = project.modifyLANPassword(encrypted, newPassword)

	default:
		return specifyUUID(network.NewResponse(true, fmt.Sprintf("project attribute `%s` not found", attribute)))
	}

	if res.IsErr {
		return specifyUUID(res)
	}

	persistLock := pm.stateLock()
	pm.persistProjectsLocked()
	persistLock.Unlock()
	return specifyUUID(network.NewResponse(false, "modified successfully"))
}

// --- deletion ---

func (pm *ProjectManager) DeleteProject(UUID string) network.Response {
	opLock := pm.opLock()
	defer opLock.Unlock()

	stateLock := pm.stateLock()
	project := pm.findProjectLocked(UUID)
	stateLock.Unlock()
	if project == nil {
		return network.NewResponse(true, fmt.Sprintf("Project with UUID `%s` not found", UUID))
	}

	projectName := project.name()
	if res := project.destroy(); res.IsErr {
		return network.NewResponse(true, fmt.Sprintf("Error deleting project: %s", res.Message))
	}

	persistLock := pm.stateLock()
	for i, candidate := range pm.projects {
		if candidate.UUID == UUID {
			pm.projects = append(pm.projects[:i], pm.projects[i+1:]...)
			break
		}
	}
	pm.persistProjectsLocked()
	persistLock.Unlock()

	return network.NewResponse(false, fmt.Sprintf("Deleted project `%s` successfully", projectName))
}
