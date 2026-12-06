package projects

import (
	"log"
	"mcp-creator/utils/files"
	mcpServer "mcp-creator/utils/projects/mcp-server"
	"regexp"
	"sync"
)

// utils/projects/main.go - aggregator for all projects utils

var projectNamePattern = regexp.MustCompile(`^[A-Za-z0-9 \._-]{5,128}$`)

type Project struct {
	// metadata
	UUID         string               `json:"id"`
	Name         string               `json:"name"`
	Status       mcpServer.StatusType `json:"-"`
	Star         bool                 `json:"star"`
	LastModified int64                `json:"lastModified"`

	// config
	Path         string `json:"path"`
	Model        string `json:"model"`
	Port         int    `json:"port"`
	LAN_password string `json:"LAN_password"`

	// runtime
	OnStatusChange func(mcpServer.StatusType, mcpServer.StatusType) `json:"-"`
	files          *files.Files                                     `json:"-"`
	server         mcpServer.Server                                 `json:"-"`
	LANPassword    string                                           `json:"-"`
	LANIssue       string                                           `json:"-"`
	runtimeStatus  *projectRuntimeStatus                            `json:"-"`
}

type projectRuntimeStatus struct {
	mu     sync.RWMutex
	status mcpServer.StatusType
}

func (s *projectRuntimeStatus) get() mcpServer.StatusType {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.status
}

func (s *projectRuntimeStatus) set(status mcpServer.StatusType) {
	s.mu.Lock()
	s.status = status
	s.mu.Unlock()
}

type ProjectManager struct {
	Projects       []Project
	models         []Model
	Files          *files.Files
	StatusChanged  func(UUID string, status mcpServer.StatusType)
	LANCredentials *LANCredentialManager
}

func CreateProjectManager(fileHelpers ...*files.Files) *ProjectManager {
	fileRef := &files.Files{}
	if len(fileHelpers) > 0 && fileHelpers[0] != nil {
		fileRef = fileHelpers[0]
	}
	projectManager := &ProjectManager{
		Projects:       []Project{},
		Files:          fileRef,
		models:         DefaultModels,
		LANCredentials: NewLANCredentialManager(systemLANKeyring{}),
	}
	if !projectManager.LANCredentials.available() {
		log.Printf("LAN master key unavailable; saved LAN credentials will remain loopback-only: %s", projectManager.LANCredentials.unavailableReason)
	}

	return projectManager
}
