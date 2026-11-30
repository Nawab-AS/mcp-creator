package mcpServer

type StatusType int

const (
	// keeping unknown as first make it the default value
	_statusUnknown StatusType = iota
	_statusOnline
	_statusOffline
	_statusIndexing
	_statusError

	// in-between states
	_statusStarting
	_statusStopping
)

type statusGroup struct {
	Online   StatusType
	Offline  StatusType
	Indexing StatusType
	Error    StatusType

	// in-between states
	Starting StatusType
	Stopping StatusType
	Unknown  StatusType
}

var Status = statusGroup{
	Online:   _statusOnline,
	Offline:  _statusOffline,
	Indexing: _statusIndexing,
	Error:    _statusError,

	Starting: _statusStarting,
	Stopping: _statusStopping,
	Unknown:  _statusUnknown,
}
