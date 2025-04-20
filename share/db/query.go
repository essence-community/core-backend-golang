package db

import (
	"regexp"
)

type Query struct {
	body          string
	input         map[string]any
	output        map[string]any
	isModifyMacro bool
	connection    *Connection
	isNeedSession bool
}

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

func (q *Query) GetBody() string {
	return q.body
}

func (q *Query) SetBody(body string) {
	q.body = body
}

func (q *Query) IsNeedSession() bool {
	return q.isNeedSession
}

func (q *Query) SetIsNeedSession(body bool) {
	q.isNeedSession = body
}

func (q *Query) GetInput() *map[string]any {
	return &q.input
}

func (q *Query) GetOutput() *map[string]any {
	return &q.output
}
func (q *Query) GetIsModifyMacro() bool {
	return q.isModifyMacro
}
func (q *Query) GetConnection() *Connection {
	return q.connection
}
func (q *Query) SetInput(input map[string]any) {
	q.input = input
}
func (q *Query) SetOutput(output map[string]any) {
	q.output = output
}
func (q *Query) SetIsModifyMacro(isModifyMacro bool) {
	q.isModifyMacro = isModifyMacro
}
func (q *Query) SetConnection(connection *Connection) {
	q.connection = connection
}
func (q *Query) HandleMacro(reg *regexp.Regexp, src string) {
	q.body = reg.ReplaceAllString(q.body, src)
}
