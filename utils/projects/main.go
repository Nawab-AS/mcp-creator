package projects

import (
	"log"
	"mcp-creator/utils/files"
	mcpServer "mcp-creator/utils/projects/mcp-server"
	"regexp"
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
	LAN_password string `json:"LAN_password"` // TODO: redundancy check

	// runtime
	OnStatusChange func(mcpServer.StatusType, mcpServer.StatusType) `json:"-"`
	files          *files.Files                                     `json:"-"`
	server         mcpServer.Server                                 `json:"-"`
	LANPassword    string                                           `json:"-"` // TODO: redundancy check
}

type ProjectManager struct {
	Projects       []Project
	models         []Model
	Files          *files.Files
	StatusChanged  func(UUID string, status mcpServer.StatusType)
	LANCredentials CredentialManager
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

	projectManager := &ProjectManager{
		Projects:       []Project{},
		Files:          fileRef,
		models:         DefaultModels,
		LANCredentials: *credentialManager,
	}

	return projectManager
}
