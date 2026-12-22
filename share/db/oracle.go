package db

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"share"
	"strings"
	"time"

	_ "github.com/sijms/go-ora/v2"
)

type Oracle struct {
	db           *sql.DB
	dbType       DBType
	name         string
	param        *share.Config
	queryTimeout time.Duration
	schema       *string
}

type OracleConnection struct {
	conn         *sql.Conn
	tx           *sql.Tx
	schema       *string
	dbType       DBType
	name         string
	queryTimeout time.Duration
}

type oracleSettings struct {
	dsn          string
	schema       *string
	poolMax      int
	poolMin      int
	queryTimeout time.Duration
}

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func oracleSettingsFrom(param *share.Config) (oracleSettings, error) {
	cs, ok := param.GetString("connectString")
	if !ok || strings.TrimSpace(cs) == "" {
		return oracleSettings{}, fmt.Errorf("connectString not found")
	}
	user, _ := param.GetString("user")
	password, _ := param.GetString("password")
	s := oracleSettings{
		dsn:     oracleDSN(cs, user, password),
		poolMax: 5,
		poolMin: 0,
	}
	if n, ok := param.GetInt("poolMax"); ok && n > 0 {
		s.poolMax = n
	}
	if n, ok := param.GetInt("poolMin"); ok && n >= 0 {
		s.poolMin = n
	}
	if n, ok := param.GetInt("queryTimeout"); ok && n > 0 {
		s.queryTimeout = time.Duration(n) * time.Second
	}
	schema, err := schemaPtr(param)
	if err != nil {
		return oracleSettings{}, err
	}
	s.schema = schema
	return s, nil
}

func oracleDSN(connectString, user, password string) string {
	if strings.Contains(connectString, "://") {
		return connectString
	}
	return "oracle://" + url.UserPassword(user, password).String() + "@" + connectString
}

func withQueryTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if d <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, d)
}

func NewOracle(name string, param *share.Config) (DataSource, error) {
	cfg, err := oracleSettingsFrom(param)
	if err != nil {
		return nil, err
	}
	sqldb, err := sql.Open("oracle", cfg.dsn)
	if err != nil {
		return nil, err
	}
	sqldb.SetMaxOpenConns(cfg.poolMax)
	sqldb.SetMaxIdleConns(cfg.poolMin)
	if err = sqldb.Ping(); err != nil {
		sqldb.Close()
		return nil, err
	}
	if cfg.schema != nil {
		if err = applyOracleSchema(context.Background(), sqldb, *cfg.schema); err != nil {
			sqldb.Close()
			return nil, err
		}
	}
	return &Oracle{
		db:           sqldb,
		dbType:       OracleType,
		name:         name,
		param:        param,
		queryTimeout: cfg.queryTimeout,
		schema:       cfg.schema,
	}, nil
}

func (o *Oracle) GetSchema() *string { return o.schema }

func (o *Oracle) GetType() DBType { return o.dbType }

func (o *Oracle) GetParam() *share.Config { return o.param }

func (o *Oracle) Ping() bool {
	ctx, cancel := withQueryTimeout(context.Background(), o.queryTimeout)
	defer cancel()
	return o.db.PingContext(ctx) == nil
}

func (o *Oracle) GetConnection() (Connection, error) {
	conn, err := o.db.Conn(context.Background())
	if err != nil {
		return nil, err
	}
	if o.schema != nil {
		if err = applyOracleSchema(context.Background(), conn, *o.schema); err != nil {
			conn.Close()
			return nil, err
		}
	}
	return &OracleConnection{
		conn:         conn,
		dbType:       o.dbType,
		schema:       o.schema,
		name:         o.name,
		queryTimeout: o.queryTimeout,
	}, nil
}

func (o *Oracle) HandleResultWithQuery(ctx context.Context, query Query, option OptionHandler) (*ResultConnection, error) {
	return streamQuery(ctx, o.db, query, o.queryTimeout, o.schema)
}

func (o *Oracle) HandleArrayWithQuery(ctx context.Context, query Query, option OptionHandler) ([]map[string]any, error) {
	ctx, cancel := withQueryTimeout(ctx, o.queryTimeout)
	defer cancel()
	return queryArray(ctx, o.db, query, o.schema)
}

func (o *Oracle) HandleSingleWithQuery(ctx context.Context, query Query, option OptionHandler) (map[string]any, bool, error) {
	arr, err := o.HandleArrayWithQuery(ctx, query, option)
	if err != nil || len(arr) == 0 {
		return nil, false, err
	}
	return arr[0], true, nil
}

func (c *OracleConnection) GetSchema() *string { return c.schema }

func (c *OracleConnection) GetType() DBType { return c.dbType }

func (c *OracleConnection) StartTx() error {
	tx, err := c.conn.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	c.tx = tx
	return nil
}

func (c *OracleConnection) Commit() error {
	if c.tx == nil {
		return nil
	}
	tx := c.tx
	c.tx = nil
	return tx.Commit()
}

func (c *OracleConnection) RollBack() error {
	if c.tx == nil {
		return nil
	}
	tx := c.tx
	c.tx = nil
	return tx.Rollback()
}

func (c *OracleConnection) Close() error { return c.Release() }

func (c *OracleConnection) Release() error {
	if c.tx != nil {
		c.tx.Rollback()
		c.tx = nil
	}
	return c.conn.Close()
}

func (c *OracleConnection) queryer() queryer {
	if c.tx != nil {
		return c.tx
	}
	return c.conn
}

func (c *OracleConnection) HandleResultWithQuery(ctx context.Context, query Query, option OptionHandler) (*ResultConnection, error) {
	return streamQuery(ctx, c.queryer(), query, c.queryTimeout, c.schema)
}

func (c *OracleConnection) HandleArrayWithQuery(ctx context.Context, query Query, option OptionHandler) ([]map[string]any, error) {
	ctx, cancel := withQueryTimeout(ctx, c.queryTimeout)
	defer cancel()
	return queryArray(ctx, c.queryer(), query, c.schema)
}

func (c *OracleConnection) HandleSingleWithQuery(ctx context.Context, query Query, option OptionHandler) (map[string]any, bool, error) {
	arr, err := c.HandleArrayWithQuery(ctx, query, option)
	if err != nil || len(arr) == 0 {
		return nil, false, err
	}
	return arr[0], true, nil
}

func streamQuery(ctx context.Context, q queryer, query Query, timeout time.Duration, schema *string) (*ResultConnection, error) {
	res := NewResultConnection()
	ctx, cancel := withQueryTimeout(ctx, timeout)
	rows, err := queryRows(ctx, q, query, schema)
	if err != nil {
		cancel()
		close(res.Result)
		return res, err
	}
	go func() {
		defer cancel()
		defer rows.Close()
		defer close(res.Result)
		for rows.Next() {
			if val, err := scanOracleRow(rows); err == nil {
				res.Result <- val
			}
		}
	}()
	return res, nil
}

func queryArray(ctx context.Context, q queryer, query Query, schema *string) ([]map[string]any, error) {
	rows, err := queryRows(ctx, q, query, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make([]map[string]any, 0)
	for rows.Next() {
		val, err := scanOracleRow(rows)
		if err != nil {
			return nil, err
		}
		res = append(res, val)
	}
	return res, rows.Err()
}

func queryRows(ctx context.Context, q queryer, query Query, schema *string) (*sql.Rows, error) {
	if schema != nil {
		if err := applyOracleSchema(ctx, q, *schema); err != nil {
			return nil, err
		}
	}
	body, args := bindParams(query, ":")
	return q.QueryContext(ctx, body, args...)
}

// oracleSchemaDB умеет сменить CURRENT_SCHEMA и прочитать её обратно.
type oracleSchemaDB interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// applyOracleSchema ставит CURRENT_SCHEMA и проверяет, что сессия в этой схеме.
func applyOracleSchema(ctx context.Context, db any, schema string) error {
	conn, ok := db.(oracleSchemaDB)
	if !ok {
		return fmt.Errorf("invalid schema")
	}
	if _, err := conn.ExecContext(ctx, "ALTER SESSION SET CURRENT_SCHEMA = "+schema); err != nil {
		return err
	}
	var current string
	if err := conn.QueryRowContext(ctx, "SELECT SYS_CONTEXT('USERENV','CURRENT_SCHEMA') FROM DUAL").Scan(&current); err != nil {
		return err
	}
	if !strings.EqualFold(current, schema) {
		return fmt.Errorf("specified schema does not exists")
	}
	return nil
}

func scanOracleRow(rows *sql.Rows) (map[string]any, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if err = rows.Scan(ptrs...); err != nil {
		return nil, err
	}
	row := make(map[string]any, len(cols))
	for i, name := range cols {
		row[name] = vals[i]
	}
	return row, nil
}
