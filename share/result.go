package share

type ResultType int

const (
	Break ResultType = iota
	Success
	Error
)

type Result struct {
	Code     ResultType
	Result   chan interface{}
	Metadata map[string]interface{}
}
