package projects

import (
	"fmt"
	"mcp-creator/utils/files"
	"mcp-creator/utils/network"
	mcpServer "mcp-creator/utils/projects/mcp-server"
	"strings"
)

// hoist for easy access
var Status = mcpServer.Status
var Now = mcpServer.Now
var InitOnnxRuntime = mcpServer.OnnxStartup

func CreateProject(UUID, name, path, model string, port int, onStatusChange func(mcpServer.StatusType, mcpServer.StatusType), files *files.Files) (*Project, error) {
	p := Project{
		// metadata
		UUID:         UUID,
		Name:         name,
		Status:       Status.Offline,
		Star:         false,
		LastModified: Now(),

		// config
		Path:  path,
		Model: model,
		Port:  port,

		// runtime
		OnStatusChange: onStatusChange,
		files:          files,
		// server:         mcpServer,
	}

	server, err := mcpServer.CreateServer(name, path, p.Model, p.Port, p.files, p.hoistStatus)
	if err != nil {
		return nil, fmt.Errorf("error creating MCP server: %w", err)
	}

	p.server = *server
	return &p, nil
}

func (p *Project) hoistStatus(from, to mcpServer.StatusType) {
	if p.OnStatusChange != nil {
		p.OnStatusChange(from, to)
	}
}

func (p *Project) Start() network.Response {
	if err := p.server.Start(); err != nil {
		p.Status = Status.Error
		return network.NewResponse(true, fmt.Sprintf("error starting server for project %s: %v", p.Name, err))
	}
	return network.NewResponse(false, "Project started successfully")
}

func (p *Project) Stop() network.Response {
	if err := p.server.Stop(); err != nil {
		p.Status = Status.Error
		return network.NewResponse(true, fmt.Sprintf("error stopping server for project %s: %v", p.Name, err))
	}
	return network.NewResponse(false, "Project stopped successfully")
}

func (p *Project) Index(onProgress func(string, string, float32)) network.Response {
	if err := p.server.IndexDirectory(onProgress); err != nil {
		p.Status = Status.Error
		return network.NewResponse(true, fmt.Sprintf("error indexing project: %v", err))
	}
	p.LastModified = Now()
	return network.NewResponse(false, "Project indexed successfully")
}

func (p *Project) Delete() network.Response {
	if err := p.server.Delete(); err != nil {
		p.Status = Status.Error
		return network.NewResponse(true, fmt.Sprintf("error deleting project data: %v", err))
	}
	p.Status = Status.Offline
	p.LastModified = Now()
	return network.NewResponse(false, "Project deleted successfully")
}

func (p *Project) ProjectModified(filepath string) (network.Response, bool) {
	modified, err := p.server.ProjectModified(filepath)
	if err != nil {
		return network.NewResponse(true, fmt.Sprintf("error checking file %q: %v", filepath, err)), false
	}
	return network.NewResponse(false, ""), modified
}

func (p *Project) FilesModified() network.Response {
	modified, err := p.server.FilesModified()
	if err != nil {
		return network.NewResponse(true, fmt.Sprintf("error checking project files: %v", err))
	} else if modified {
		return network.NewResponse(true, "project files have changed")
	}
	return network.NewResponse(false, "")
}

// modify project functions

func (p *Project) ModifyName(newName string) network.Response {
	if !projectNamePattern.MatchString(newName) {
		return network.NewResponse(true, "name: contains invalid characters or has an invalid length")
	}
	if newName == p.Name {
		return network.NewResponse(false, "Project name is unchanged")
	}
	p.server.RenameMCPServer(newName)
	p.Name = newName
	p.LastModified = Now()
	return network.NewResponse(false, "Project name updated successfully")
}

func (p *Project) ModifyModel(newModel string) network.Response {
	if strings.TrimSpace(newModel) == "" {
		return network.NewResponse(true, "model: cannot be empty")
	}
	if newModel == p.Model {
		return network.NewResponse(false, "Project model is unchanged")
	}
	wasRunning := p.server.IsRunning()
	oldModel := p.Model
	if err := p.server.ResetModel(newModel); err != nil {
		return network.NewResponse(true, fmt.Sprintf("error changing model: %v", err))
	}
	rollback := func(cause error) network.Response {
		if err := p.server.ResetModel(oldModel); err != nil {
			return network.NewResponse(true, fmt.Sprintf("%v; failed to restore previous model: %v", cause, err))
		}
		if res := p.Index(nil); res.IsErr {
			return network.NewResponse(true, fmt.Sprintf("%v; previous model restored but reindexing failed: %s", cause, res.Message))
		}
		if wasRunning {
			if err := p.server.Start(); err != nil {
				return network.NewResponse(true, fmt.Sprintf("%v; previous model restored but server restart failed: %v", cause, err))
			}
		}
		return network.NewResponse(true, fmt.Sprintf("%v; previous model and index restored", cause))
	}

	if res := p.Index(nil); res.IsErr {
		return rollback(fmt.Errorf("reindex with new model: %s", res.Message))
	}
	if wasRunning {
		if err := p.server.Start(); err != nil {
			return rollback(fmt.Errorf("restart with new model: %w", err))
		}
	}
	p.Model = newModel
	p.LastModified = Now()
	return network.NewResponse(false, "Project model updated successfully")
}

func (p *Project) ModifyPort(newPort int) network.Response {
	if newPort < network.MinPort || newPort > network.MaxPort {
		return network.NewResponse(true, fmt.Sprintf("port: must be between %d and %d", network.MinPort, network.MaxPort))
	}
	if newPort == p.Port {
		return network.NewResponse(false, "Project port is unchanged")
	}

	wasRunning := p.server.IsRunning()
	oldPort := p.Port
	if wasRunning {
		if err := p.server.Stop(); err != nil {
			return network.NewResponse(true, fmt.Sprintf("error stopping server before port change: %v", err))
		}
	}
	p.server.Port = newPort
	p.Port = newPort
	if wasRunning {
		if err := p.server.Start(); err != nil {
			p.server.Port = oldPort
			p.Port = oldPort
			if rollbackErr := p.server.Start(); rollbackErr != nil {
				return network.NewResponse(true, fmt.Sprintf("port change failed: %v; rollback failed: %v", err, rollbackErr))
			}
			return network.NewResponse(true, fmt.Sprintf("error starting server on new port: %v", err))
		}
	}
	p.LastModified = Now()
	return network.NewResponse(false, "Project port updated successfully")
}
