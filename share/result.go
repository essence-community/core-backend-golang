// Package share содержит систему обработки результатов для асинхронных операций
package share

// ResultType определяет тип результата операции
type ResultType int

// Константы для типов результатов
const (
	Break   ResultType = iota // Операция прервана
	Success ResultType = iota // Операция выполнена успешно
	Error   ResultType = iota // Операция завершилась с ошибкой
)

// Result представляет результат асинхронной операции
// Содержит тип результата, канал для данных и метаданные
type Result struct {
	Code     ResultType     // Тип результата (Break, Success, Error)
	Result   chan any       // Канал для передачи данных результата
	Metadata map[string]any // Метаданные операции (время выполнения, статистика и т.д.)
}

// NewResult создает новый экземпляр Result с типом Success
//
// Возвращает:
//   - Result: Новый экземпляр результата с инициализированными полями
//
// Пример:
//
//	result := NewResult()
func NewResult() *Result {
	return &Result{
		Code:     Success,
		Result:   make(chan any),
		Metadata: make(map[string]any),
	}
}

// NewSingleResultWithData создает результат с одним значением
// Автоматически отправляет данные в канал и закрывает его
//
// Параметры:
//   - data: Данные для отправки в канал (может быть nil)
//
// Возвращает:
//   - Result: Результат с отправленными данными
//
// Пример:
//
//	result := NewSingleResultWithData("Operation completed")
func NewSingleResultWithData(data any) *Result {
	res := NewResult()
	if data == nil {
		// Если данные nil, просто закрываем канал
		go func() {
			close(res.Result)
		}()
	} else {
		// Отправляем данные и закрываем канал
		go func() {
			res.Result <- data
			close(res.Result)
		}()
	}
	return res
}

// NewArrayResultWithData создает результат с массивом значений
// Автоматически отправляет все элементы массива в канал и закрывает его
//
// Параметры:
//   - data: Массив данных для отправки
//
// Возвращает:
//   - Result: Результат с отправленными данными
//
// Пример:
//
//	result := NewArrayResultWithData([]any{"item1", "item2", "item3"})
func NewArrayResultWithData(data []any) *Result {
	res := NewResult()
	go func() {
		for _, val := range data {
			res.Result <- val
		}
		close(res.Result)
	}()
	return res
}

// NewResultWithCode создает новый экземпляр Result с указанным типом
//
// Параметры:
//   - code: Тип результата (Break, Success, Error)
//
// Возвращает:
//   - Result: Новый экземпляр результата с указанным типом
func NewResultWithCode(code ResultType) *Result {
	return &Result{
		Code:     code,
		Result:   make(chan any),
		Metadata: make(map[string]any),
	}
}

// NewSingleResultWithCodeAndData создает результат с одним значением
// Автоматически отправляет данные в канал и закрывает его
//
// Параметры:
//   - code: Тип результата
//   - data: Данные для отправки в канал (может быть nil)
//
// Возвращает:
//   - Result: Результат с отправленными данными
//
// Пример:
//
//	result := NewSingleResultWithCodeAndData(Success, "Operation completed")
func NewSingleResultWithCodeAndData(code ResultType, data any) *Result {
	res := NewResultWithCode(code)
	if data == nil {
		// Если данные nil, просто закрываем канал
		go func() {
			close(res.Result)
		}()
	} else {
		// Отправляем данные и закрываем канал
		go func() {
			res.Result <- data
			close(res.Result)
		}()
	}
	return res
}

// NewArrayResultWithCodeAndData создает результат с массивом значений
// Отправляет все элементы массива в канал последовательно
//
// Параметры:
//   - code: Тип результата
//   - data: Массив данных для отправки
//
// Возвращает:
//   - Result: Результат с отправленными данными
//
// Пример:
//
//	result := NewArrayResultWithCodeAndData(Success, []any{"item1", "item2", "item3"})
func NewArrayResultWithCodeAndData(code ResultType, data []any) *Result {
	res := NewResultWithCode(code)
	go func() {
		for _, val := range data {
			res.Result <- val
		}
		close(res.Result)
	}()
	return res
}

// ReadResult читает все данные из канала результата
// Используется для очистки канала и предотвращения утечек памяти
//
// Параметры:
//   - res: Указатель на результат для чтения
//
// Пример:
//
//	ReadResult(&result) // Очищает канал результата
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
