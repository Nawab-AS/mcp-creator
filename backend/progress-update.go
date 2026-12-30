package backend

import (
	"sync"
	"uuid"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// ProjectStatus enum
type progressStatus int

const (
	ProgressStatusStart progressStatus = iota
	ProgressStatusProgress
	ProgressStatusComplete
	ProgressStatusError
)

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
	p.setStatus(int(ProgressStatusStart))

	return p
}

var statusLabels = map[int]string{
	int(ProgressStatusStart):    "Starting",
	int(ProgressStatusProgress): "In progress",
	int(ProgressStatusComplete): "Complete",
	int(ProgressStatusError):    "Failed",
}

func (p *ProgressUpdate) setStatus(status int) {
	label, exists := statusLabels[status]
	if !exists {
		label = "Unknown"
	}
	p.IsComplete = status == int(ProgressStatusComplete)
	p.IsError = status == int(ProgressStatusError)

	p.Status = int(status)
	p.StatusLabel = label
}

func (p *ProgressUpdate) update(status progressStatus, message string, progress float32) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.setStatus(int(status))
	p.Message = message
	p.Progress = progress
	p.events.Emit("progress-update", p)
}

// requests frontend sync but with optional idempotency
var idempotencyKeys = map[string]bool{} // similar to a slice but O(1) instead of O(n)
func (b *Backend) RequestSync(idempodencyKeyRaw ...string) {
	if len(idempodencyKeyRaw) > 0 {
		idempodencyKey := idempodencyKeyRaw[0]
		if idempotencyKeys[idempodencyKey] {
			return
		}
		idempotencyKeys[idempodencyKey] = true
	}

	b.app.Event.Emit("request-sync")
}
