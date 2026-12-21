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

func CreateProject(UUID, name, path, model string, port int, onStatusChange func(mcpServer.StatusType, mcpServer.StatusType), files *files.Files, encryptedLANPassword, LANPassword string) (*Project, error) {
	p := Project{
		// metadata
		UUID:         UUID,
		Name:         name,
		Status:       Status.Offline,
		Star:         false,
		LastModified: Now(),

		// config
		Path:         path,
		Model:        model,
		Port:         port,
		LAN_password: encryptedLANPassword,
		LANPassword:  LANPassword,

		// runtime
		OnStatusChange: onStatusChange,
		files:          files,
		// server:         mcpServer,
	}

	server, err := mcpServer.CreateServer(name, path, p.Model, p.Port, p.LANPassword, p.files, p.hoistStatus)
	if err != nil {
		return nil, fmt.Errorf("error creating MCP server: %w", err)
	}

	p.server = *server
	return &p, nil
}

func (p *Project) hoistStatus(from, to mcpServer.StatusType) {
	p.Status = to
	if p.OnStatusChange != nil {
		p.OnStatusChange(from, to)
	}
}

func (p *Project) IsExposedToLAN() bool { // TODO: redundancy check
	if p.LAN_password == "" || !p.server.IsRunning() {
		return false
	}
	return true
}

func (p *Project) Start() network.Response {
	if err := p.server.Start(); err != nil {
		return network.NewResponse(true, fmt.Sprintf("error starting server for project %s: %v", p.Name, err))
	}
	return network.NewResponse(false, "Project started successfully")
}

func (p *Project) Stop() network.Response {
	if err := p.server.Stop(); err != nil {
		return network.NewResponse(true, fmt.Sprintf("error stopping server for project %s: %v", p.Name, err))
	}
	return network.NewResponse(false, "Project stopped successfully")
}

func (p *Project) Index(onProgress func(string, string, float32)) network.Response {
	p.LastModified = Now()
	if err := p.server.IndexDirectory(onProgress); err != nil {
		return network.NewResponse(true, fmt.Sprintf("error indexing project: %v", err))
	}
	return network.NewResponse(false, "Project indexed successfully")
}

func (p *Project) Delete() network.Response {
	if err := p.server.Delete(); err != nil {
		return network.NewResponse(true, fmt.Sprintf("error deleting project data: %v", err))
	}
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

	} else if newModel == p.Model {
		return network.NewResponse(false, "Project model is unchanged")
	}
	p.LastModified = Now()

	if err := p.server.ModifyModel(newModel); err != nil {
		return network.NewResponse(true, fmt.Sprintf("error changing model: %v", err))
	}

	p.Model = newModel
	return network.NewResponse(false, "Project model updated successfully")
}

func (p *Project) ModifyLANPassword(encrypted, password string) network.Response { // TODO: redundancy check
	p.LastModified = Now()
	wasRunning := p.server.IsRunning()
	oldEncrypted, oldPassword := p.LAN_password, p.LANPassword
	if wasRunning {
		if res := p.Stop(); res.IsErr {
			return network.NewResponse(true, fmt.Sprintf("error stopping server before LAN settings change: %v", res.Message))
		}
	}
	p.LAN_password = encrypted
	p.LANPassword = password
	p.server.LANPassword = password
	if wasRunning {
		if res := p.Start(); res.IsErr {
			p.LAN_password = oldEncrypted
			p.LANPassword = oldPassword
			p.server.LANPassword = oldPassword
			if rollbackErr := p.server.Start(); rollbackErr != nil {
				return network.NewResponse(true, fmt.Sprintf("LAN settings change failed: %v; rollback failed: %v", res.Message, rollbackErr))
			}
			return network.NewResponse(true, fmt.Sprintf("error restarting server with LAN settings: %v", res.Message))
		}
	}

	return network.NewResponse(false, "LAN settings updated successfully")
}

func (p *Project) ModifyPort(newPort int) network.Response {
	if newPort < network.MinPort || newPort > network.MaxPort {
		return network.NewResponse(true, fmt.Sprintf("port: must be between %d and %d", network.MinPort, network.MaxPort))

	} else if newPort == p.Port {
		return network.NewResponse(false, "Project port is unchanged")
	}
	p.LastModified = Now()

	wasRunning := p.server.IsRunning()
	if wasRunning {
		if err := p.server.Stop(); err != nil {
			return network.NewResponse(true, fmt.Sprintf("error stopping server before port change: %v", err))
		}
	}
	p.server.Port = newPort
	p.Port = newPort
	if wasRunning {
		if err := p.server.Start(); err != nil {
			return network.NewResponse(true, fmt.Sprintf("error starting server on new port: %v", err))
		}
	}

	return network.NewResponse(false, "Project port updated successfully")
}
