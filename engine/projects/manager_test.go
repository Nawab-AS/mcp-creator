package projects

import (
	"testing"
)

func TestHasRunningProjects(t *testing.T) {
	tests := []struct {
		name    string
		status  ProjectStatus
		wantRun bool
	}{
		{name: "offline", status: ProjectStatusOffline, wantRun: false},
		{name: "starting", status: ProjectStatusStarting, wantRun: true},
		{name: "online", status: ProjectStatusOnline, wantRun: true},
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
