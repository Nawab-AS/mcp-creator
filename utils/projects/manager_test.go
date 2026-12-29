package projects

import (
	mcpServer "mcp-creator/utils/projects/mcp-server"
	"testing"
)

func TestHasRunningProjects(t *testing.T) {
	tests := []struct {
		name    string
		status  mcpServer.StatusType
		wantRun bool
	}{
		{name: "offline", status: mcpServer.Status.Offline, wantRun: false},
		{name: "starting", status: mcpServer.Status.Starting, wantRun: true},
		{name: "online", status: mcpServer.Status.Online, wantRun: true},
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
