package engine

import (
	"testing"

	mcpServer "mcp-creator/engine/projects/mcp-server"
)

func TestHasRunningProjects(t *testing.T) {
	tests := []struct {
		name    string
		status  ProjectStatusType
		wantRun bool
	}{
		{name: "offline", status: mcpServer.StatusOffline, wantRun: false},
		{name: "starting", status: mcpServer.StatusStarting, wantRun: true},
		{name: "online", status: mcpServer.StatusOnline, wantRun: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			manager := &ProjectManager{projects: []*project{{UUID: "test", status: test.status}}}
			if got := manager.HasRunningProjects(); got != test.wantRun {
				t.Fatalf("HasRunningProjects() = %v, want %v", got, test.wantRun)
			}
		})
	}
}
