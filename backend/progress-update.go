package backend

import (
	"sync"
	"uuid"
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

type ProgressStatusDetails struct {
	Label      string `json:"label"`
	IsComplete bool   `json:"isComplete"`
	IsError    bool   `json:"isError"`
}

// the actual progress update struct
type ProgressUpdate struct {
	UUID     string  `json:"uuid"`
	Name     string  `json:"name"`
	Message  string  `json:"message,omitempty"`
	Progress float32 `json:"progress"`
	Status   int     `json:"status"`

	emit func(string, ...any) bool `json:"-"`
	mu   *sync.Mutex               `json:"-"`
}

func (b *Backend) createProgressUpdate(name, message string) ProgressUpdate {
	p := ProgressUpdate{
		UUID:     uuid.NewV4().String(),
		Name:     name,
		Message:  message,
		Progress: 0,
		Status:   statusNumber(ProgressStatus.Start),
		emit:     b.app.Event.Emit,
		mu:       &sync.Mutex{},
	}

	return p
}

func (b *Backend) GetProgressStatusDetails(status int) ProgressStatusDetails {
	switch status {
	case statusNumber(ProgressStatus.Start):
		return ProgressStatusDetails{Label: statusLabel(ProgressStatus.Start)}
	case statusNumber(ProgressStatus.Progress):
		return ProgressStatusDetails{Label: statusLabel(ProgressStatus.Progress)}
	case statusNumber(ProgressStatus.Complete):
		return ProgressStatusDetails{Label: statusLabel(ProgressStatus.Complete), IsComplete: true}
	case statusNumber(ProgressStatus.Error):
		return ProgressStatusDetails{Label: statusLabel(ProgressStatus.Error), IsError: true}
	default:
		return ProgressStatusDetails{Label: statusLabel(progressStatusType(status))}
	}
}

func statusNumber(status progressStatusType) int {
	return int(status)
}

func statusLabel(status progressStatusType) string {
	switch status {
	case _progressStatusStart:
		return "Starting"
	case _progressStatusProgress:
		return "In progress"
	case _progressStatusComplete:
		return "Complete"
	case _progressStatusError:
		return "Failed"
	default:
		return "Working"
	}
}

func (p *ProgressUpdate) update(status progressStatusType, message string, progress float32) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.Status = statusNumber(status)
	p.Message = message
	p.Progress = progress
	snapshot := ProgressUpdate{
		UUID:     p.UUID,
		Name:     p.Name,
		Message:  p.Message,
		Progress: p.Progress,
		Status:   p.Status,
	}
	p.emit("progress-update", snapshot)
}
