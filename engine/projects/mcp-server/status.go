package mcpServer

// StatusType is the server lifecycle state. It is a string so it can be
// forwarded to the frontend verbatim without any numeric-enum mapping.
type StatusType string

const (
	// keeping unknown as first makes it the default (zero) value
	StatusUnknown  StatusType = "Unknown"
	StatusOnline   StatusType = "Online"
	StatusOffline  StatusType = "Offline"
	StatusIndexing StatusType = "Indexing"
	StatusError    StatusType = "Error"

	// in-between states
	StatusStarting StatusType = "Starting"
	StatusStopping StatusType = "Stopping"
)

// NormalizeStatus maps a raw status onto a known StatusType so that zero
// values or external inputs never leak out as empty/undefined strings.
func NormalizeStatus(raw string) StatusType {
	switch StatusType(raw) {
	case StatusOnline, StatusOffline, StatusIndexing, StatusError, StatusStarting, StatusStopping:
		return StatusType(raw)
	default:
		return StatusUnknown
	}
}

// PhaseType is the coarse stage of a long-running operation (runtime startup,
// indexing, model downloads). Values are lowercase to match the raw strings
// already emitted across the engine and consumed by the backend.
type PhaseType string

const (
	PhaseStart    PhaseType = "start"
	PhaseProgress PhaseType = "progress"
	PhaseComplete PhaseType = "complete"
	PhaseError    PhaseType = "error"
)

// NormalizePhase maps a raw phase onto a known PhaseType; anything unknown
// falls back to PhaseError, which surfaces visibly in the UI.
func NormalizePhase(raw string) PhaseType {
	switch PhaseType(raw) {
	case PhaseStart, PhaseProgress, PhaseComplete:
		return PhaseType(raw)
	default:
		return PhaseError
	}
}
