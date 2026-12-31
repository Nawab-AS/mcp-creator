package backend

// events-response.go - simple wrapper to avoid JS Promise<Error>
// Example usage:
// 1. return engine.NewResponse(true, "<Error message>") // for error
// 2. return engine.NewResponse(false, "<Success message>") // for success

type Response struct {
	IsErr   bool
	Message string
}

func NewResponse(isErr bool, message string) Response {
	return Response{
		IsErr:   isErr,
		Message: message,
	}
}

// respond translates an engine error into a frontend response. A nil error
// yields a success response carrying successMessage.
func respond(err error, successMessage string) Response {
	if err != nil {
		return NewResponse(true, err.Error())
	}
	return NewResponse(false, successMessage)
}
