package engine

import (
	"fmt"
	"log"
	"mcp-creator/engine/network"
	mcpServer "mcp-creator/engine/projects/mcp-server"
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

func (pm *ProjectManager) statusChangeHandler(UUID string) func(ProjectStatusType, ProjectStatusType) {
	return func(oldStatus, newStatus ProjectStatusType) {
		if pm.StatusChanged != nil {
			pm.StatusChanged(UUID, newStatus)
		}
	}
}

// --- lifecycle ---
func (pm *ProjectManager) StartRuntime(onProgress func(status mcpServer.PhaseType, message string, progress float32)) error {
	err := mcpServer.OnnxStartup(onProgress)
	if err != nil {
		return fmt.Errorf("starting ONNX Runtime: %w", err)
	}
	return nil
}

func (pm *ProjectManager) StartAllProjects() []string {
	failures := make([]string, 0)
	for _, project := range pm.projectPointers() {
		if err := project.start(); err != nil {
			failures = append(failures, fmt.Sprintf("error starting project %s: %s", project.UUID, err))
		}
	}
	return failures
}

func (pm *ProjectManager) HasRunningProjects() bool {
	for _, project := range pm.projectPointers() {
		status := project.stateSnapshot().Status
			if status == mcpServer.StatusOnline || status == mcpServer.StatusStarting {
			return true
		}
	}
	return false
}

func (pm *ProjectManager) StopAllProjects() error {
	var failures []string
	for _, project := range pm.projectPointers() {
		if err := project.stop(); err != nil {
			failures = append(failures, fmt.Sprintf("%s: %s", project.name(), err))
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("failed to stop projects: %s", strings.Join(failures, "; "))
	}
	return nil
}

func (pm *ProjectManager) StartProject(UUID string) error {
	lock := pm.stateLock()
	project := pm.findProjectLocked(UUID)
	lock.Unlock()
	if project == nil {
		return fmt.Errorf("project with UUID `%s` not found", UUID)
	}
	return project.start()
}

func (pm *ProjectManager) StopProject(UUID string) error {
	lock := pm.stateLock()
	project := pm.findProjectLocked(UUID)
	lock.Unlock()
	if project == nil {
		return fmt.Errorf("project with UUID `%s` not found", UUID)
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

func (pm *ProjectManager) ReindexProject(UUID string, onProgress func(status mcpServer.PhaseType, message string, progress float32)) error {
	lock := pm.stateLock()
	project := pm.findProjectLocked(UUID)
	lock.Unlock()
	if project == nil {
		return fmt.Errorf("project with UUID `%s` not found", UUID)
	}
	return project.index(onProgress)
}

// --- creation ---

func (pm *ProjectManager) CreateProject(name, path, model string, port int, lanPassword string) (string, error) {
	opLock := pm.opLock()
	defer opLock.Unlock()

	stateLock := pm.stateLock()
	unlockAndReturn := func(uuid string, err error) (string, error) {
		stateLock.Unlock()
		return uuid, err
	}

	if port == -1 {
		port = pm.getAvailablePortLocked()
		if port == -1 {
			return unlockAndReturn("", fmt.Errorf("port: no available ports"))
		}
	}

	if err := pm.validateProjectNameLocked(name, ""); err != nil {
		return unlockAndReturn("", err)
	} else if err := pm.validateProjectPathLocked(path, ""); err != nil {
		return unlockAndReturn("", err)
	} else if !pm.isModelAvailableLocked(model) {
		return unlockAndReturn("", fmt.Errorf("model: not available"))
	} else if err := pm.isPortAvailableLocked(port); err != nil {
		return unlockAndReturn("", err)
	} else if lanPassword != "" {
		if err := validateLANPassword(lanPassword); err != nil {
			return unlockAndReturn("", fmt.Errorf("LAN password: %v", err))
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
			return unlockAndReturn("", fmt.Errorf("LAN password: master key unavailable"))
		}
		config.EncryptedLANPassword = encrypted
		config.LANPassword = lanPassword
	}

	project, err := newProject(config, pm.Files, pm.statusChangeHandler(config.UUID))
	if err != nil {
		return unlockAndReturn("", fmt.Errorf("creating project %s: %v", name, err))
	}

	pm.projects = append(pm.projects, project)
	pm.persistProjectsLocked()
	stateLock.Unlock()

	// Start outside the state lock: server startup is slow and its status
	// callbacks only need the project's own locks. The op lock still
	// guarantees no other create/modify/delete runs concurrently.
	if err := project.start(); err != nil {
		return "", fmt.Errorf("starting project %s: %v", name, err)
	}
	return project.UUID, nil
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

func (pm *ProjectManager) ModifyProject(UUID string, attribute string, value any) error {
	opLock := pm.opLock()
	defer opLock.Unlock()

	stateLock := pm.stateLock()
	project := pm.findProjectLocked(UUID)
	stateLock.Unlock()
	if project == nil {
		return fmt.Errorf("project with UUID `%s` not found", UUID)
	}

	specifyUUID := func(err error) error {
		if err == nil {
			return nil
		}
		return fmt.Errorf("project with UUID `%s`: %v", UUID, err)
	}

	switch attribute {
	case "name":
		newName, ok := value.(string)
		if !ok {
			return specifyUUID(fmt.Errorf("name: must be a string"))
		}
		stateLock := pm.stateLock()
		validation := pm.validateProjectNameLocked(newName, UUID)
		stateLock.Unlock()
		if validation != nil {
			return specifyUUID(validation)
		}
		if err := project.modifyName(newName); err != nil {
			return specifyUUID(err)
		}

	case "model":
		newModel, ok := value.(string)
		if !ok {
			return specifyUUID(fmt.Errorf("model: must be a string"))
		}
		if !pm.isModelAvailable(newModel) {
			return specifyUUID(fmt.Errorf("model `%s` is not available", newModel))
		}
		if err := project.modifyModel(newModel); err != nil {
			return specifyUUID(err)
		}

	case "port":
		newPort, ok := value.(int)
		if !ok {
			return specifyUUID(fmt.Errorf("port: must be an integer"))
		}
		stateLock := pm.stateLock()
		validation := pm.isPortAvailableLocked(newPort, UUID)
		stateLock.Unlock()
		if validation != nil {
			return specifyUUID(validation)
		}
		if err := project.modifyPort(newPort); err != nil {
			return specifyUUID(err)
		}

	case "star":
		newStar, ok := value.(bool)
		if !ok {
			return specifyUUID(fmt.Errorf("star: must be a boolean"))
		}
		project.setStar(newStar)

	case "LANPassword":
		newPassword, ok := value.(string)
		if !ok {
			return specifyUUID(fmt.Errorf("LAN password: must be a string"))
		}
		if newPassword != "" {
			if err := validateLANPassword(newPassword); err != nil {
				return specifyUUID(err)
			}
		}
		encrypted := ""
		if newPassword != "" {
			var err error
			encrypted, err = pm.LANCredentials.encrypt(UUID, newPassword)
			if err != nil {
				return specifyUUID(fmt.Errorf("LAN password: master key unavailable"))
			}
		}
		if err := project.modifyLANPassword(encrypted, newPassword); err != nil {
			return specifyUUID(err)
		}

	default:
		return specifyUUID(fmt.Errorf("project attribute `%s` not found", attribute))
	}

	persistLock := pm.stateLock()
	pm.persistProjectsLocked()
	persistLock.Unlock()
	return nil
}

// --- deletion ---

func (pm *ProjectManager) DeleteProject(UUID string) error {
	opLock := pm.opLock()
	defer opLock.Unlock()

	stateLock := pm.stateLock()
	project := pm.findProjectLocked(UUID)
	stateLock.Unlock()
	if project == nil {
		return fmt.Errorf("project with UUID `%s` not found", UUID)
	}

	projectName := project.name()
	if err := project.destroy(); err != nil {
		return fmt.Errorf("deleting project: %v", err)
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

	log.Printf("deleted project %q (%s)", projectName, UUID)
	return nil
}
