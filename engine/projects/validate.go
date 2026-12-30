package projects

import (
	"fmt"
	"mcp-creator/engine/files"
	"mcp-creator/engine/network"
)

// Validation helpers. All of them read pm.projects and therefore must be
// called with pm.stateLock held (see the *Locked suffix convention in manager.go).

func (pm *ProjectManager) validateProjectNameLocked(name, excludeUUID string) error {
	if len(name) < 5 || len(name) > 128 {
		return fmt.Errorf("name: must be between 5 and 128 characters")
	}
	if !projectNamePattern.MatchString(name) {
		return fmt.Errorf("name: contains invalid characters (only letters, numbers, spaces, dashes, underscores, and periods are allowed)")
	}
	for _, project := range pm.projects {
		if project.UUID != excludeUUID && project.name() == name {
			return fmt.Errorf("name: project with this name already exists")
		}
	}
	return nil
}

func (pm *ProjectManager) validateProjectPathLocked(path, excludeUUID string) error {
	if path == "" {
		return fmt.Errorf("path: cannot be empty")
	}
	exists, err := files.Exists(path)
	if err != nil {
		return fmt.Errorf("path: folder is not accessible: %v", err)
	}
	if !exists {
		return fmt.Errorf("path: folder does not exist")
	}
	for _, project := range pm.projects {
		if project.UUID != excludeUUID && project.stateSnapshot().Path == path {
			return fmt.Errorf("path: project with this folder already exists")
		}
	}
	return nil
}

func (pm *ProjectManager) isPortAvailableLocked(port int, excludeUUIDs ...string) error {
	excludeUUID := ""
	if len(excludeUUIDs) > 0 {
		excludeUUID = excludeUUIDs[0]
	}
	if port == -1 {
		return fmt.Errorf("port: invalid port number")
	}
	for _, project := range pm.projects {
		if project.UUID != excludeUUID && project.stateSnapshot().Port == port {
			return fmt.Errorf("port: project with this port already exists")
		}
	}
	if _, err := network.IsPortAvailable(port); err != nil {
		return fmt.Errorf("port: %v", err)
	}
	return nil
}
