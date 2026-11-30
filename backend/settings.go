package backend

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func (b *Backend) OpenStorageDir() {
	path := b.projectManager.Files.GetStoragePath()
	var command *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		command = exec.Command("open", path)
	case "windows":
		command = exec.Command("explorer", strings.ReplaceAll(path, "/", "\\"))
	default:
		command = exec.Command("xdg-open", path)
	}
	if err := command.Start(); err != nil {
		b.showInfoDialog(fmt.Sprintf("Could not open storage directory: %v", err))
	}
}

func (b *Backend) Uninstall() {
	if result := b.projectManager.StopAllProjects(); result.IsErr {
		b.showInfoDialog(result.Message)
		return
	}
	if err := os.RemoveAll(b.projectManager.Files.GetStoragePath()); err != nil {
		b.showInfoDialog("Error during uninstall: " + err.Error())
		return
	}
	b.forceClose()
}

func (b *Backend) showInfoDialog(message string) {
	b.app.Dialog.Info().
		SetTitle("MCP Creator").
		SetMessage(message).
		Show()
}
