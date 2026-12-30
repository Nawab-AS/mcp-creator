package mcpServer

type StatusType int

const (
	// keeping unknown as first make it the default value
	StatusUnknown StatusType = iota
	StatusOnline
	StatusOffline
	StatusIndexing
	StatusError

	// in-between states
	StatusStarting
	StatusStopping
)
