package db

import (
	"regexp"
)

type Query struct {
	body          string
	input         map[string]interface{}
	output        map[string]interface{}
	isModifyMacro bool
	connection    *Connection
}

func (q *Query) GetBody() string {
	return q.body
}

func (q *Query) GetInput() map[string]interface{} {
	return q.input
}

func (q *Query) GetOutput() map[string]interface{} {
	return q.output
}
func (q *Query) GetIsModifyMacro() bool {
	return q.isModifyMacro
}
func (q *Query) GetConnection() *Connection {
	return q.connection
}
func (q *Query) SetInput(input map[string]interface{}) {
	q.input = input
}
func (q *Query) SetOutput(output map[string]interface{}) {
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
