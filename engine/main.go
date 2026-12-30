package utils

import (
	"fmt"
	"mcp-creator/engine/files"
	"mcp-creator/engine/network"
	engine "mcp-creator/engine/projects"
	"os"
)

// aggregator for all utils

type Utils struct {
	Files          *files.Files
	Network        *network.Network // TODO: check if network needs to  to be exposed
	ProjectManager *engine.ProjectManager
}

func Init() *Utils {
	utils := &Utils{
		Files:   &files.Files{},
		Network: &network.Network{},
	}
	utils.ProjectManager = engine.CreateProjectManager(utils.Files)

	return utils
}

func (u *Utils) Uninstall() error {
	if err := os.RemoveAll(u.Files.GetStoragePath()); err != nil {
		fmt.Printf("Error removing config directory: %v\n", err)
		return err
	}
	return nil
}
