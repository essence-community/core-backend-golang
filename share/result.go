package share

type ResultType int

const (
	Break ResultType = iota
	Success
	Error
)

type Result struct {
	Code     ResultType
	Result   chan any
	Metadata map[string]any
}

func NewResult() Result {
	return Result{
		Code:     Success,
		Result:   make(chan any),
		Metadata: make(map[string]any),
	}
}

func NewResultWithCode(code ResultType) Result {
	return Result{
		Code:     code,
		Result:   make(chan any),
		Metadata: make(map[string]any),
	}
}

func ReadResult(res *Result) {
	go func() {
		for {
			_, ok := <-res.Result
			if !ok {
				break
			}
		}
	}()
}
