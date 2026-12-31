package utils

import (
	"fmt"
	"mcp-creator/engine/files"
	"mcp-creator/engine/network"
	engine "mcp-creator/engine/projects"
	"os"
)

// aggregator for engine

type Engine struct {
	Files          *files.Files
	Network        *network.Network // TODO: check if network needs to  to be exposed
	ProjectManager *engine.ProjectManager
}

func Init() *Engine {
	Engine := &Engine{
		Files:   &files.Files{},
		Network: &network.Network{},
	}
	Engine.ProjectManager = engine.CreateProjectManager(Engine.Files)

	return Engine
}

func (u *Engine) Uninstall() error {
	if err := os.RemoveAll(u.Files.GetStoragePath()); err != nil {
		fmt.Printf("Error removing config directory: %v\n", err)
		return err
	}
	return nil
}
