package projects

import (
	"mcp-creator/utils/files"
	"mcp-creator/utils/network"
)

func getUUID(UUIDs ...string) string {
	if len(UUIDs) > 0 {
		return UUIDs[0]
	}
	return ""
}

func (pm *ProjectManager) validateProjectName(name string, UUIDs ...string) network.Response {
	UUID := getUUID(UUIDs...)
	if len(name) < 5 || len(name) > 128 {
		return network.NewResponse(true, "name: must be between 5 and 128 characters")

	} else if !projectNamePattern.MatchString(name) {
		return network.NewResponse(true, "name: contains invalid characters (only letters, numbers, spaces, dashes, underscores, and periods are allowed)")

	}

	// check for duplicates
	for _, p := range pm.Projects {
		if p.Name == name && p.UUID != UUID {
			return network.NewResponse(true, "name: project with this name already exists")
		}
	}

	return network.NewResponse(false, "")
}

func (pm *ProjectManager) validateProjectPath(path string, UUIDs ...string) network.Response {
	UUID := getUUID(UUIDs...)
	if path == "" {
		return network.NewResponse(true, "path: cannot be empty")

	} else if exists, err := files.Exists(path); err != nil {
		return network.NewResponse(true, "path: folder is not accessible: "+err.Error())

	} else if !exists {
		return network.NewResponse(true, "path: folder does not exist")
	}

	// check for duplicates
	for _, p := range pm.Projects {
		if p.Path == path && p.UUID != UUID {
			return network.NewResponse(true, "path: project with this folder already exists")
		}
	}

	return network.NewResponse(false, "")
}

func (pm *ProjectManager) isPortAvailable(port int, UUIDs ...string) network.Response {
	UUID := getUUID(UUIDs...)
	if port == -1 {
		return network.NewResponse(true, "port: invalid port number")
	}

	// check for duplicates
	for _, p := range pm.Projects {
		if p.Port == port && p.UUID != UUID {
			return network.NewResponse(true, "port: project with this port already exists")
		}
	}

	// check if port is available
	if _, err := network.IsPortAvailable(port); err != nil {
		return network.NewResponse(true, "port: "+err.Error())
	}
	return network.NewResponse(false, "")
}
