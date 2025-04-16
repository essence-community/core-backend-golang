package db

type DBType int

type ResultConnection struct {
	Result   chan interface{}
	Metadata map[string]interface{}
}

type Connection interface {
	GetType() string
	StartTx() error
	HandleResultWithQuery(Query) (ResultConnection, error)
	Commit() error
	RollBack() error
	Close() error
	Release() error
}
