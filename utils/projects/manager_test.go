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
			manager := &ProjectManager{Projects: []Project{{Status: test.status}}}
			if got := manager.HasRunningProjects(); got != test.wantRun {
				t.Fatalf("HasRunningProjects() = %v, want %v", got, test.wantRun)
			}
		})
	}
}

func TestLANExposureStatus(t *testing.T) {
	tests := []struct {
		name    string
		project Project
		want    string
	}{
		{name: "disabled is hidden", want: ""},
		{name: "key unavailable", project: Project{LAN_password: "encrypted", LANIssue: "master-key-unavailable"}, want: "Master key unavailable"},
		{name: "decryption failed", project: Project{LAN_password: "encrypted", LANIssue: "could-not-decrypt"}, want: "Could not decrypt"},
		{name: "configured server offline", project: Project{LAN_password: "encrypted", LANPassword: "Correct1!"}, want: "LAN offline"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.project.LANExposureStatus(); got != test.want {
				t.Fatalf("LANExposureStatus() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestProjectRuntimeStatusSurvivesValueCopy(t *testing.T) {
	original := Project{
		Status: Status.Offline,
		runtimeStatus: &projectRuntimeStatus{
			status: Status.Offline,
		},
	}
	storedCopy := original

	original.hoistStatus(Status.Offline, Status.Online)
	if got := storedCopy.CurrentStatus(); got != Status.Online {
		t.Fatalf("copied project status = %v, want %v", got, Status.Online)
	}
}
