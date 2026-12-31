package backend

import (
	"fmt"
	engine "mcp-creator/engine/projects"
	"sync"
	"uuid"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const SYNC = ""

type ProgressUpdate struct {
	UUID       string  `json:"uuid"`
	Name       string  `json:"name"`
	Message    string  `json:"message"`
	Progress   float32 `json:"progress"`
	Status     string  `json:"status"`
	IsComplete bool    `json:"isComplete"`
	IsError    bool    `json:"isError"`

	events *application.EventManager `json:"-"`
	mu     *sync.Mutex               `json:"-"`
}

// HoistProgressUpdates is a dummy function to make `ProgressUpdate`
// exported to frontend bindings
func (b *Backend) HoistProgressUpdates() []ProgressUpdate {
	return nil
}

func (b *Backend) createProgressUpdate(name string) ProgressUpdate {
	p := ProgressUpdate{
		UUID:     uuid.NewV4().String(),
		Name:     name,
		Message:  "",
		Progress: 0,

		events: b.app.Event, // passes down the emit function
		mu:     &sync.Mutex{},
	}
	p.setStatus(engine.PhaseStart)

	return p
}

func (p *ProgressUpdate) setStatus(status engine.ProjectPhase) {
	switch status {
	case engine.PhaseComplete:
		p.IsComplete = true
	case engine.PhaseError:
		p.IsError = true
	default:
		status = engine.NormalizeProjectPhase(string(status))
	}

	p.Status = string(status)
}

func (p *ProgressUpdate) MappedUpdater[T comparable](mappings map[T]engine.ProjectPhase, ignoreUnmapped bool, shouldSyncIdempotencyKeys ...string) func(status T, message string, progress float32) {
	return func(rawStatus T, message string, progress float32) {
		status, ok := mappings[rawStatus]
		if !ok {
			if !ignoreUnmapped {
				fmt.Printf("Error: raw status `%v` is not in mapping in updater `%s`\n", rawStatus, p.Name)
			}
			return
		}

		switch status {
		case engine.PhaseError:
			progress = 0
		case engine.PhaseComplete:
			progress = 1
		}

		p.update(status, message, progress, shouldSyncIdempotencyKeys...)
	}
}

func (p *ProgressUpdate) Updater(shouldSyncIdempotencyKeys ...string) func(status engine.ProjectPhase, message string, progress float32) {
	return func(status engine.ProjectPhase, message string, progress float32) {
		p.update(status, message, progress, shouldSyncIdempotencyKeys...)
	}
}

func (p *ProgressUpdate) update(status engine.ProjectPhase, message string, progress float32, shouldSyncIdempotencyKeys ...string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.setStatus(status)
	p.Message = message
	p.Progress = progress
	p.events.Emit("progress-update", p)
	if shouldSyncIdempotencyKeys != nil {
		p.RequestSync(shouldSyncIdempotencyKeys...)
	}
}

// requests frontend sync but with optional idempotency
var idempotencyKeys = map[string]bool{} // similar to a slice but O(1) instead of O(n)
func (b *ProgressUpdate) RequestSync(idempodencyKeyRaw ...string) {
	if len(idempodencyKeyRaw) > 0 && idempodencyKeyRaw[0] != SYNC {
		idempodencyKey := idempodencyKeyRaw[0]
		if idempotencyKeys[idempodencyKey] {
			return
		}
		idempotencyKeys[idempodencyKey] = true
	}

	b.events.Emit("request-sync")
}

func (b *Backend) RequestSync() {
	b.app.Event.Emit("request-sync")
}
