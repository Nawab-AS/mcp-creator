package utils

import (
	"fmt"
	"mcp-creator/utils/files"
	"mcp-creator/utils/network"
	"mcp-creator/utils/projects"
	"os"
)

// aggregator for all utils

type Utils struct {
	Files          *files.Files
	Network        *network.Network // TODO: check if network needs to  to be exposed
	ProjectManager *projects.ProjectManager
}

func Init() *Utils {
	utils := &Utils{
		Files:   &files.Files{},
		Network: &network.Network{},
	}
	utils.ProjectManager = projects.CreateProjectManager(utils.Files)

	return utils
}

func (u *Utils) Uninstall() error {
	if err := os.RemoveAll(u.Files.GetStoragePath()); err != nil {
		fmt.Printf("Error removing config directory: %v\n", err)
		return err
	}
	return nil
}
