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

func NewSingleResultWithCodeAndData(code ResultType, data any) Result {
	res := NewResultWithCode(code)
	if data == nil {
		go func() {
			close(res.Result)
		}()
	} else {
		go func() {
			res.Result <- data
			close(res.Result)
		}()
	}
	return res
}

func NewArrayResultWithCodeAndData(code ResultType, data []any) Result {
	res := NewResultWithCode(code)
	go func() {
		for _, val := range data {
			res.Result <- val
		}
		close(res.Result)
	}()
	return res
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
