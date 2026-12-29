package projects

import (
	"mcp-creator/utils/files"
	"mcp-creator/utils/network"
)

// Validation helpers. All of them read pm.projects and therefore must be
// called with pm.stateMu held (see the *Locked suffix convention in manager.go).

func (pm *ProjectManager) validateProjectNameLocked(name, excludeUUID string) network.Response {
	if len(name) < 5 || len(name) > 128 {
		return network.NewResponse(true, "name: must be between 5 and 128 characters")
	}
	if !projectNamePattern.MatchString(name) {
		return network.NewResponse(true, "name: contains invalid characters (only letters, numbers, spaces, dashes, underscores, and periods are allowed)")
	}
	for _, project := range pm.projects {
		if project.UUID != excludeUUID && project.name() == name {
			return network.NewResponse(true, "name: project with this name already exists")
		}
	}
	return network.NewResponse(false, "")
}

func (pm *ProjectManager) validateProjectPathLocked(path, excludeUUID string) network.Response {
	if path == "" {
		return network.NewResponse(true, "path: cannot be empty")
	}
	exists, err := files.Exists(path)
	if err != nil {
		return network.NewResponse(true, "path: folder is not accessible: "+err.Error())
	}
	if !exists {
		return network.NewResponse(true, "path: folder does not exist")
	}
	for _, project := range pm.projects {
		if project.UUID != excludeUUID && project.stateSnapshot().Path == path {
			return network.NewResponse(true, "path: project with this folder already exists")
		}
	}
	return network.NewResponse(false, "")
}

func (pm *ProjectManager) isPortAvailableLocked(port int, excludeUUIDs ...string) network.Response {
	excludeUUID := ""
	if len(excludeUUIDs) > 0 {
		excludeUUID = excludeUUIDs[0]
	}
	if port == -1 {
		return network.NewResponse(true, "port: invalid port number")
	}
	for _, project := range pm.projects {
		if project.UUID != excludeUUID && project.stateSnapshot().Port == port {
			return network.NewResponse(true, "port: project with this port already exists")
		}
	}
	if _, err := network.IsPortAvailable(port); err != nil {
		return network.NewResponse(true, "port: "+err.Error())
	}
	return network.NewResponse(false, "")
}
