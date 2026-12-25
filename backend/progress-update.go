package backend

import (
	"sync"
	"uuid"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// ProjectStatus enum
type progressStatusType int

const (
	_progressStatusStart = iota
	_progressStatusProgress
	_progressStatusComplete
	_progressStatusError
)

type progressStatusGroup struct {
	Start    progressStatusType
	Progress progressStatusType
	Complete progressStatusType
	Error    progressStatusType
}

var ProgressStatus = progressStatusGroup{
	Start:    _progressStatusStart,
	Progress: _progressStatusProgress,
	Complete: _progressStatusComplete,
	Error:    _progressStatusError,
}

type ProgressUpdate struct {
	UUID        string  `json:"uuid"`
	Name        string  `json:"name"`
	Message     string  `json:"message"`
	Progress    float32 `json:"progress"`
	Status      int     `json:"status"`
	StatusLabel string  `json:"statusLabel"`
	IsComplete  bool    `json:"isComplete"`
	IsError     bool    `json:"isError"`

	events *application.EventManager `json:"-"`
	mu     *sync.Mutex               `json:"-"`
}

// HoistProgressUpdates is a dummy function to make `ProgressUpdate`
// exported to frontend bindings
func (b *Backend) HoistProgressUpdates() []ProgressUpdate {
	return nil
}

func (b *Backend) createProgressUpdate(name, message string) ProgressUpdate {
	p := ProgressUpdate{
		UUID:     uuid.NewV4().String(),
		Name:     name,
		Message:  message,
		Progress: 0,

		events: b.app.Event, // passes down the emit function
		mu:     &sync.Mutex{},
	}
	p.setStatus(int(ProgressStatus.Start))

	return p
}

var statusLabels = map[int]string{
	int(ProgressStatus.Start):    "Starting",
	int(ProgressStatus.Progress): "In progress",
	int(ProgressStatus.Complete): "Complete",
	int(ProgressStatus.Error):    "Failed",
}

func (p *ProgressUpdate) setStatus(status int) {
	label, exists := statusLabels[status]
	if !exists {
		label = "Unknown"
	}
	p.IsComplete = status == int(ProgressStatus.Complete)
	p.IsError = status == int(ProgressStatus.Error)

	p.Status = int(status)
	p.StatusLabel = label
}

func (p *ProgressUpdate) update(status progressStatusType, message string, progress float32) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.setStatus(int(status))
	p.Message = message
	p.Progress = progress
	p.events.Emit("progress-update", p)
}
