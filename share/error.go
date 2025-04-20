package share

type GateError struct {
	Code    int
	Message string
}

// Error implements ProcessError.
func (g *GateError) Error() string {
	return g.Message
}

// GetResult implements ProcessError.
func (g *GateError) GetResult() *Result {
	res := NewResult()
	go func() {
		res.Result <- g
		close(res.Result)
	}()
	return &res
}

type ProcessError interface {
	error
	GetResult() *Result
}

func NewProcessError(code int, msg string) ProcessError {
	return &GateError{
		Code:    code,
		Message: msg,
	}
}

func NewGateError(code int, msg string) GateError {
	return GateError{
		Code:    code,
		Message: msg,
	}
}
