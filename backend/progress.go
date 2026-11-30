package backend

import "fmt"

type ProgressUpdate struct {
	ID        string  `json:"id"`
	Operation string  `json:"operation"`
	Name      string  `json:"name"`
	Status    string  `json:"status"`
	Progress  float32 `json:"progress"`
	Complete  bool    `json:"complete"`
	Error     string  `json:"error,omitempty"`
}

func (b *Backend) emitProgressUpdate(operation, name, status string, progress float32, complete bool, err string) {
	update := ProgressUpdate{
		ID:        fmt.Sprintf("%s-%s", operation, name),
		Operation: operation,
		Name:      name,
		Status:    status,
		Progress:  progress,
		Complete:  complete,
		Error:     err,
	}

	b.app.Event.Emit("progress-update", update)

	if err != "" {
		b.app.Event.Emit("error", operation, name, err)
	} else if complete {
		b.app.Event.Emit("completed", operation, name)
	} else if progress == 0 {
		b.app.Event.Emit("started", operation, name)
	} else {
		b.app.Event.Emit("progress", operation, name, progress)
	}
}

func progressStatus(operation, phase string) string {
	switch operation {
	case "model-download":
		if phase == "complete" {
			return "Downloaded"
		}
		return "Downloading"
	case "model-delete":
		if phase == "complete" {
			return "Deleted"
		}
		return "Deleting"
	case "project-index":
		if phase == "complete" {
			return "Indexed"
		}
		return "Indexing"
	case "onnxruntime-download":
		if phase == "complete" {
			return "Installed"
		}
		return "Downloading"
	default:
		return phase
	}
}
