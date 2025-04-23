package share

type GateError struct {
	Code    int
	Message string
}

// GetCode implements ProcessError.
func (g *GateError) GetCode() int {
	return g.Code
}

// Error implements ProcessError.
func (g *GateError) Error() string {
	return g.Message
}

// GetResult implements ProcessError.
func (g *GateError) GetResult() *Result {
	res := NewSingleResultWithCodeAndData(Error, g)

	return &res
}

type ProcessError interface {
	error
	GetCode() int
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
