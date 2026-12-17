// Package db содержит структуру Query для работы с SQL запросами
package db

import (
	"regexp"
)

// Query представляет SQL запрос с параметрами и настройками
// Содержит тело запроса, входные/выходные параметры и флаги управления
type Query struct {
	body          string         // SQL тело запроса
	input         map[string]any // Входные параметры для запроса
	output        map[string]any // Выходные параметры запроса
	isModifyMacro bool           // Флаг модификации макросов в запросе
	connection    *Connection    // Соединение с базой данных
	isNeedSession bool           // Флаг необходимости сессии для выполнения запроса
}

// NewQuery создает новый объект запроса
//
// Параметры:
//   - body: SQL тело запроса
//
// Возвращает:
//   - Query: Новый объект запроса с инициализированными полями
//
// Особенности:
//   - isNeedSession по умолчанию true
//   - isModifyMacro по умолчанию false
//   - connection по умолчанию nil
func NewQuery(body string) Query {
	return Query{
		body:          body,
		input:         make(map[string]any),
		output:        make(map[string]any),
		isModifyMacro: false,
		connection:    nil,
		isNeedSession: true,
	}
}

// GetBody возвращает SQL тело запроса
//
// Возвращает:
//   - string: SQL тело запроса
func (q *Query) GetBody() string {
	return q.body
}

// SetBody устанавливает SQL тело запроса
//
// Параметры:
//   - body: Новое SQL тело запроса
func (q *Query) SetBody(body string) {
	q.body = body
}

// IsNeedSession проверяет, требуется ли сессия для выполнения запроса
//
// Возвращает:
//   - bool: true если сессия требуется, false в противном случае
func (q *Query) IsNeedSession() bool {
	return q.isNeedSession
}

// SetIsNeedSession устанавливает флаг необходимости сессии
//
// Параметры:
//   - body: Флаг необходимости сессии
func (q *Query) SetIsNeedSession(body bool) {
	q.isNeedSession = body
}

// GetInput возвращает указатель на карту входных параметров
//
// Возвращает:
//   - *map[string]any: Указатель на карту входных параметров
func (q *Query) GetInput() *map[string]any {
	return &q.input
}

// GetOutput возвращает указатель на карту выходных параметров
//
// Возвращает:
//   - *map[string]any: Указатель на карту выходных параметров
func (q *Query) GetOutput() *map[string]any {
	return &q.output
}

// GetIsModifyMacro проверяет, включена ли модификация макросов
//
// Возвращает:
//   - bool: true если модификация макросов включена, false в противном случае
func (q *Query) GetIsModifyMacro() bool {
	return q.isModifyMacro
}

// GetConnection возвращает указатель на соединение с базой данных
//
// Возвращает:
//   - *Connection: Указатель на соединение с БД
func (q *Query) GetConnection() *Connection {
	return q.connection
}

// SetInput устанавливает входные параметры запроса
//
// Параметры:
//   - input: Карта входных параметров
func (q *Query) SetInput(input map[string]any) {
	q.input = input
}

// SetOutput устанавливает выходные параметры запроса
//
// Параметры:
//   - output: Карта выходных параметров
func (q *Query) SetOutput(output map[string]any) {
	q.output = output
}

// SetIsModifyMacro устанавливает флаг модификации макросов
//
// Параметры:
//   - isModifyMacro: Флаг модификации макросов
func (q *Query) SetIsModifyMacro(isModifyMacro bool) {
	q.isModifyMacro = isModifyMacro
}

// SetConnection устанавливает соединение с базой данных
//
// Параметры:
//   - connection: Указатель на соединение с БД
func (q *Query) SetConnection(connection *Connection) {
	q.connection = connection
}

// HandleMacro обрабатывает макросы в SQL запросе
// Заменяет все вхождения регулярного выражения на указанную строку
//
// Параметры:
//   - reg: Регулярное выражение для поиска макросов
//   - src: Строка для замены найденных макросов
//
// Пример:
//
//	query.HandleMacro(regexp.MustCompile(`\$\{user_id\}`), "123")
func (q *Query) HandleMacro(reg *regexp.Regexp, src string) {
	q.body = reg.ReplaceAllString(q.body, src)
}
