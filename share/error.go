// Package share содержит систему обработки ошибок для HTTP API
package share

// GateError представляет структурированную ошибку с кодом и сообщением
// Используется для стандартизированной обработки ошибок в API
type GateError struct {
	Code    int    // HTTP код ошибки (например, 400, 404, 500)
	Message string // Сообщение об ошибке для пользователя
}

// GetCode возвращает код ошибки
// Реализует интерфейс ProcessError
func (g *GateError) GetCode() int {
	return g.Code
}

// Error возвращает сообщение об ошибке
// Реализует стандартный интерфейс error
func (g *GateError) Error() string {
	return g.Message
}

// GetResult создает объект Result с информацией об ошибке
// Реализует интерфейс ProcessError
//
// Возвращает:
//   - *Result: Объект результата с типом Error и данными ошибки
func (g *GateError) GetResult() *Result {
	res := NewSingleResultWithCodeAndData(Error, g)
	return res
}

// ProcessError - интерфейс для обработки ошибок в системе
// Объединяет стандартный интерфейс error с дополнительными методами
// для получения кода ошибки и создания результата
type ProcessError interface {
	error               // Стандартный интерфейс ошибки
	GetCode() int       // Получение кода ошибки
	GetResult() *Result // Создание объекта результата
}

// NewProcessError создает новый экземпляр ProcessError
//
// Параметры:
//   - code: HTTP код ошибки
//   - msg: Сообщение об ошибке
//
// Возвращает:
//   - ProcessError: Новый экземпляр ошибки
//
// Пример:
//
//	err := NewProcessError(404, "Resource not found")
func NewProcessError(code int, msg string) ProcessError {
	return &GateError{
		Code:    code,
		Message: msg,
	}
}

// NewGateError создает новый экземпляр GateError (не интерфейс)
//
// Параметры:
//   - code: HTTP код ошибки
//   - msg: Сообщение об ошибке
//
// Возвращает:
//   - GateError: Новый экземпляр ошибки
//
// Пример:
//
//	err := NewGateError(500, "Internal server error")
func NewGateError(code int, msg string) GateError {
	return GateError{
		Code:    code,
		Message: msg,
	}
}
