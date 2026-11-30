package backend

import (
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func (b *Backend) registerCloseHandler() {
	b.mainWindow = b.app.Window.Current()
	var allowClose atomic.Bool

	b.mainWindow.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if allowClose.Load() {
			return
		}
		event.Cancel()
		if b.projectManager == nil || !b.projectManager.HasRunningProjects() {
			b.app.Event.Emit("exit-ack")
			return
		}
		b.app.Event.Emit("Soft-exit")
	})

	b.app.Event.On("exit-ack", func(_ *application.CustomEvent) {
		allowClose.Store(true)
		b.mainWindow.Close()
	})
}

func (b *Backend) forceClose() {
	b.mainWindow.Close()
	b.app.Quit()
}
