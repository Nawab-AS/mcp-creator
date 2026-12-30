package engine

import (
	"testing"
)

func TestHasRunningProjects(t *testing.T) {
	tests := []struct {
		name    string
		status  ProjectStatusType
		wantRun bool
	}{
		{name: "offline", status: ProjectStatus["Offline"], wantRun: false},
		{name: "starting", status: ProjectStatus["Starting"], wantRun: true},
		{name: "online", status: ProjectStatus["Online"], wantRun: true},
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
