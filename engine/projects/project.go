package engine

import (
	"fmt"
	"mcp-creator/engine/files"
	mcpServer "mcp-creator/engine/projects/mcp-server"
)

var now = mcpServer.Now

// newProject builds a project and its MCP server. The server reports status
// changes through project.setStatus, which is safe to pass before the server
// is attached because it only touches the project's own state.
func newProject(config projectConfig, fileManager *files.Files, onStatusChange func(ProjectStatusType, ProjectStatusType)) (*project, error) {
	if fileManager == nil {
		return nil, fmt.Errorf("file manager is not initialized")
	}

	project := &project{
		UUID:                 config.UUID,
		Name:                 config.Name,
		status:               mcpServer.StatusOffline,
		star:                 config.Star,
		lastModified:         config.LastModified,
		path:                 config.Path,
		model:                config.Model,
		port:                 config.Port,
		encryptedLANPassword: config.EncryptedLANPassword,
		lanPassword:          config.LANPassword,
		onStatusChange:       onStatusChange,
		files:                fileManager,
	}

	server, err := mcpServer.CreateServer(config.Name, config.Path, config.Model, config.Port, config.LANPassword, fileManager, project.setStatus)
	if err != nil {
		return nil, fmt.Errorf("create MCP server: %w", err)
	}
	project.server = server
	return project, nil
}

// --- reads ---

// stateSnapshot copies the snapshot-visible fields without querying the server.
func (p *project) stateSnapshot() ProjectSnapshot {
	lock := p.stateLock()
	defer lock.Unlock()
	return ProjectSnapshot{
		UUID:         p.UUID,
		Name:         p.Name,
		Status:       p.status,
		Star:         p.star,
		LastModified: p.lastModified,
		Path:         p.path,
		Model:        p.model,
		Port:         p.port,
	}
}

// snapshot returns the point-in-time state including live runtime values
// (LAN exposure, server running). Only this method may query the server.
func (p *project) snapshot() ProjectSnapshot {
	// Query the server before taking the state lock: server status callbacks
	// acquire it, so holding it across server calls would risk lock inversion.
	running := p.server.IsRunning()

	lock := p.stateLock()
	defer lock.Unlock()
	return ProjectSnapshot{
		UUID:         p.UUID,
		Name:         p.Name,
		Status:       p.status,
		Star:         p.star,
		LastModified: p.lastModified,
		Path:         p.path,
		Model:        p.model,
		Port:         p.port,
		exposedToLAN: p.encryptedLANPassword != "" && running,
		running:      running,
	}
}

func (p *project) name() string {
	lock := p.stateLock()
	defer lock.Unlock()
	return p.Name
}

// lanPasswordValue returns the decrypted LAN password (empty when not set).
func (p *project) lanPasswordValue() string {
	lock := p.stateLock()
	defer lock.Unlock()
	return p.lanPassword
}

// record returns the persistent representation for disk storage.
func (p *project) record() projectRecord {
	lock := p.stateLock()
	defer lock.Unlock()
	return projectRecord{
		UUID:                 p.UUID,
		Name:                 p.Name,
		Star:                 p.star,
		LastModified:         p.lastModified,
		Path:                 p.path,
		Model:                p.model,
		Port:                 p.port,
		EncryptedLANPassword: p.encryptedLANPassword,
	}
}

// --- writes ---

func (p *project) setStar(star bool) {
	lock := p.stateLock()
	defer lock.Unlock()
	p.star = star
}

func (p *project) touch() {
	lock := p.stateLock()
	defer lock.Unlock()
	p.lastModified = now()
}

// setStatus stores a server status transition and forwards it to the manager.
// Called from server goroutines; must never call back into the server while
// holding the state lock (see snapshot for the lock-ordering rule).
func (p *project) setStatus(from, to ProjectStatusType) {
	to = mcpServer.NormalizeStatus(string(to))

	lock := p.stateLock()
	p.status = to
	lock.Unlock()

	if from == to {
		return
	}

	if p.onStatusChange != nil {
		p.onStatusChange(from, to)
	}
}

// --- lifecycle (serialized per project via opLock) ---

func (p *project) start() error {
	lock := p.opLock()
	defer lock.Unlock()
	return p.startLocked()
}

func (p *project) stop() error {
	lock := p.opLock()
	defer lock.Unlock()
	return p.stopLocked()
}

func (p *project) startLocked() error { // opLock must be held
	if err := p.server.Start(); err != nil {
		return fmt.Errorf("starting server for project %s: %v", p.name(), err)
	}
	return nil
}

func (p *project) stopLocked() error { // opLock must be held
	if err := p.server.Stop(); err != nil {
		return fmt.Errorf("stopping server for project %s: %v", p.name(), err)
	}
	return nil
}

func (p *project) index(onProgress func(status mcpServer.PhaseType, message string, progress float32)) error {
	lock := p.opLock()
	defer lock.Unlock()

	p.touch()
	if err := p.server.IndexDirectory(onProgress); err != nil {
		return fmt.Errorf("indexing project: %v", err)
	}
	return nil
}

// destroy stops the server and removes the project's indexed data.
func (p *project) destroy() error {
	lock := p.opLock()
	defer lock.Unlock()

	if err := p.server.Delete(); err != nil {
		return fmt.Errorf("deleting project data: %v", err)
	}
	return nil
}

// --- config modifications (serialized per project via opLock) ---
// Validation (uniqueness, availability, ranges) lives in the manager; these
// methods only guard against concurrent server mutation.

func (p *project) modifyName(newName string) error {
	lock := p.opLock()
	defer lock.Unlock()

	if p.name() == newName {
		return nil
	}

	p.server.RenameMCPServer(newName)

	lock2 := p.stateLock()
	p.Name = newName
	p.lastModified = now()
	lock2.Unlock()
	return nil
}

func (p *project) modifyModel(newModel string) error {
	lock := p.opLock()
	defer lock.Unlock()

	if p.stateSnapshot().Model == newModel {
		return nil
	}

	if err := p.server.ModifyModel(newModel); err != nil {
		return fmt.Errorf("changing model: %v", err)
	}

	lock2 := p.stateLock()
	p.model = newModel
	p.lastModified = now()
	lock2.Unlock()
	return nil
}

func (p *project) modifyPort(newPort int) error {
	lock := p.opLock()
	defer lock.Unlock()

	if p.stateSnapshot().Port == newPort {
		return nil
	}

	wasRunning := p.server.IsRunning()
	if wasRunning {
		if err := p.server.Stop(); err != nil {
			return fmt.Errorf("stopping server before port change: %v", err)
		}
	}

	lock2 := p.stateLock()
	p.port = newPort
	p.lastModified = now()
	lock2.Unlock()
	p.server.Port = newPort

	if wasRunning {
		if err := p.server.Start(); err != nil {
			return fmt.Errorf("starting server on new port: %v", err)
		}
	}
	return nil
}

// modifyLANPassword swaps the LAN credentials, restarting the server when it
// was running. On restart failure the previous credentials are restored.
func (p *project) modifyLANPassword(encrypted, password string) error {
	lock := p.opLock()
	defer lock.Unlock()

	wasRunning := p.server.IsRunning()
	if wasRunning {
		if err := p.stopLocked(); err != nil {
			return fmt.Errorf("stopping server before LAN settings change: %v", err)
		}
	}

	lock2 := p.stateLock()
	oldEncrypted, oldPassword := p.encryptedLANPassword, p.lanPassword
	p.encryptedLANPassword = encrypted
	p.lanPassword = password
	p.lastModified = now()
	lock2.Unlock()
	p.server.LANPassword = password

	if !wasRunning {
		return nil
	}

	if err := p.startLocked(); err != nil {
		lock3 := p.stateLock()
		p.encryptedLANPassword, p.lanPassword = oldEncrypted, oldPassword
		lock3.Unlock()
		p.server.LANPassword = oldPassword

		if rollbackErr := p.server.Start(); rollbackErr != nil {
			return fmt.Errorf("LAN settings change failed: %v; rollback failed: %v", err, rollbackErr)
		}
		return fmt.Errorf("restarting server with LAN settings: %v", err)
	}
	return nil
}
