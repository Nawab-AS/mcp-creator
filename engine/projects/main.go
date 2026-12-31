package engine

import (
	"log"
	"mcp-creator/engine/files"
	mcpServer "mcp-creator/engine/projects/mcp-server"
	"regexp"
)

// engine/projects/main.go - aggregator for all project utils

var projectNamePattern = regexp.MustCompile(`^[A-Za-z0-9 \._-]{5,128}$`)

// Lock keys. Locks live in the Files.Mutex map (not in the structs) so that
// ProjectManager values can be copied safely (the backend stores one by value).
//
// Lock ordering (never acquire in reverse):
//  1. manager state   - projects slice + model registry
//  2. manager ops     - serializes project create/modify/delete/index
//  3. project state   - one project's snapshot-visible fields
//  4. project ops     - serializes one project's lifecycle/config changes
//  5. model ops       - serializes model download/delete
const (
	managerStateLockKey     = "projects-manager-state"
	managerOperationLockKey = "projects-manager-operation"
	modelsOperationLockKey  = "models-operation"
)

func projectStateLockKey(UUID string) string {
	return "project-state:" + UUID
}

func projectOperationLockKey(UUID string) string {
	return "project-operation:" + UUID
}

// project is the mutable internal representation of a project.
// ProjectManager returns immutable ProjectSnapshot values for external reads.
type project struct {
	// identity
	UUID string
	Name string

	// metadata
	status       ProjectStatusType
	star         bool
	lastModified int64

	// config
	path                 string
	model                string
	port                 int
	encryptedLANPassword string

	// runtime
	onStatusChange func(ProjectStatusType, ProjectStatusType)
	files          *files.Files
	server         *mcpServer.Server
	lanPassword    string
}

// ProjectSnapshot is an immutable, point-in-time view of a project.
type ProjectSnapshot struct {
	UUID         string
	Name         string
	Status       ProjectStatusType
	Star         bool
	LastModified int64
	Path         string
	Model        string
	Port         int

	// live runtime fields, only populated by project.snapshot()
	exposedToLAN bool
	running      bool
}

func (snapshot ProjectSnapshot) IsExposedToLAN() bool {
	return snapshot.exposedToLAN
}

// IsRunning reports whether the project's MCP server is currently serving.
func (snapshot ProjectSnapshot) IsRunning() bool {
	return snapshot.running
}

// projectRecord is the on-disk representation of a project's persistent config.
type projectRecord struct {
	UUID                 string `json:"id"`
	Name                 string `json:"name"`
	Star                 bool   `json:"star"`
	LastModified         int64  `json:"lastModified"`
	Path                 string `json:"path"`
	Model                string `json:"model"`
	Port                 int    `json:"port"`
	EncryptedLANPassword string `json:"LAN_password"`
}

// projectConfig is the internal construction input for newProject.
type projectConfig struct {
	UUID                 string
	Name                 string
	Path                 string
	Model                string
	Port                 int
	Star                 bool
	LastModified         int64
	EncryptedLANPassword string
	LANPassword          string
}

type ProjectManager struct {
	projects       []*project
	models         []Model
	Files          *files.Files
	StatusChanged  func(UUID string, status ProjectStatusType)
	LANCredentials CredentialManager
}

// ProjectStatusType mirrors mcpServer.StatusType so callers can compare
// statuses without depending on the internal mcp-server package.
type ProjectStatusType = mcpServer.StatusType

// ProjectPhase mirrors mcpServer.PhaseType, the coarse stage of a
// long-running operation (runtime startup, indexing, model downloads).
type ProjectPhase = mcpServer.PhaseType

// Phase values mirrored for callers that should not depend on the
// internal mcp-server package.
const (
	PhaseStart    = mcpServer.PhaseStart
	PhaseProgress = mcpServer.PhaseProgress
	PhaseComplete = mcpServer.PhaseComplete
	PhaseError    = mcpServer.PhaseError
)

// NormalizeProjectPhase maps a raw phase string onto a known ProjectPhase.
func NormalizeProjectPhase(raw string) ProjectPhase {
	return mcpServer.NormalizePhase(raw)
}

// --- locking helpers ---
// stateLock guards the projects slice and the model registry.
// opLock serializes long-running project operations so validation and
// persistence observe a consistent view.
// Project-level locks are keyed by UUID (names are mutable).

func (pm *ProjectManager) stateLock() *files.FileLock {
	return pm.Files.Mutex(managerStateLockKey).Lock()
}

func (pm *ProjectManager) opLock() *files.FileLock {
	return pm.Files.Mutex(managerOperationLockKey).Lock()
}

func (pm *ProjectManager) modelsOpLock() *files.FileLock {
	return pm.Files.Mutex(modelsOperationLockKey).Lock()
}

func (p *project) stateLock() *files.FileLock {
	return p.files.Mutex(projectStateLockKey(p.UUID)).Lock()
}

func (p *project) opLock() *files.FileLock {
	return p.files.Mutex(projectOperationLockKey(p.UUID)).Lock()
}

func CreateProjectManager(fileHelpers ...*files.Files) *ProjectManager {
	fileRef := &files.Files{}
	if len(fileHelpers) > 0 && fileHelpers[0] != nil {
		fileRef = fileHelpers[0]
	}

	credentialManager, err := NewLANCredentialManager()
	if err != nil {
		log.Fatalf("create LAN credential manager: %v", err)
	}

	return &ProjectManager{
		projects:       make([]*project, 0),
		Files:          fileRef,
		models:         cloneModels(DefaultModels),
		LANCredentials: *credentialManager,
	}
}
