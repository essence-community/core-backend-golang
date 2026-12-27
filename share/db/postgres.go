package db

import (
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"regexp"
	"share"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lib/pq/oid"
)

type Postgres struct {
	Pool         *pgxpool.Pool
	dbType       DBType
	name         string
	param        *share.Config
	schema       *string
	queryTimeout time.Duration
}

// GetParam implements DataSource.
func (p *Postgres) GetParam() *share.Config {
	return p.param
}

// Ping implements DataSource.
// Subtle: this method shadows the method (Pool).Ping of Postgres.Pool.
func (p *Postgres) Ping() bool {
	ctx, cancel := withQueryTimeout(context.Background(), p.queryTimeout)
	defer cancel()
	if err := p.Pool.Ping(ctx); err != nil {
		return false
	}
	return true
}

type PostgresConnection struct {
	*pgxpool.Conn
	tx           pgx.Tx
	dbType       DBType
	name         string
	schema       *string
	queryTimeout time.Duration
}

var MATCH_PARAM = regexp.MustCompile(`(--.*?$)|(\/\*[\s\S]*?\*\/)|('[^']*?')|("[^"]*?")|(::?)([a-zA-Z0-9_]+)`)

// Close implements Connection.
func (p *PostgresConnection) Close() error {
	return p.Release()
}

func (c *PostgresConnection) GetSchema() *string { return c.schema }

// Commit implements Connection.
func (p *PostgresConnection) Commit() error {
	if p.tx != nil {
		tx := p.tx
		p.tx = nil
		return tx.Commit(context.Background())
	}
	return nil
}

// GetType implements Connection.
func (p *PostgresConnection) GetType() DBType {
	return p.dbType
}

// HandleResultWithQuery implements Connection.
func (p *PostgresConnection) HandleResultWithQuery(context context.Context, query Query, option OptionHandler) (*ResultConnection, error) {
	conn := p.Conn.Conn()
	if p.tx != nil {
		conn = p.tx.Conn()
	}
	ctx, cancel := withQueryTimeout(context, p.queryTimeout)
	res, err := handleResultWithQuery(ctx, conn, query, option)
	if err != nil {
		cancel()
		return res, err
	}
	out := NewResultConnection()
	out.Metadata = res.Metadata
	go func() {
		defer cancel()
		defer close(out.Result)
		for val := range res.Result {
			out.Result <- val
		}
	}()
	return out, nil
}

func (p *PostgresConnection) HandleSingleWithQuery(context context.Context, query Query, option OptionHandler) (res map[string]any, ok bool, err error) {
	conn := p.Conn.Conn()
	if p.tx != nil {
		conn = p.tx.Conn()
	}

	ctx, cancel := withQueryTimeout(context, p.queryTimeout)
	defer cancel()
	arr, err := handleArrayWithQuery(ctx, conn, query, option)

	if err != nil {
		return
	}

	if len(arr) == 0 {
		return res, false, nil
	}

	res = arr[0]

	return res, true, nil
}

func (p *PostgresConnection) HandleArrayWithQuery(context context.Context, query Query, option OptionHandler) ([]map[string]any, error) {
	conn := p.Conn.Conn()
	if p.tx != nil {
		conn = p.tx.Conn()
	}
	ctx, cancel := withQueryTimeout(context, p.queryTimeout)
	defer cancel()
	return handleArrayWithQuery(ctx, conn, query, option)
}

// Release implements Connection.
func (p *PostgresConnection) Release() error {
	p.Conn.Release()
	return nil
}

// RollBack implements Connection.
func (p *PostgresConnection) RollBack() error {
	if p.tx != nil {
		tx := p.tx
		p.tx = nil
		return tx.Rollback(context.Background())
	}
	return nil
}

// StartTx implements Connection.
func (p *PostgresConnection) StartTx() error {
	tx, err := p.Conn.Begin(context.Background())
	if err != nil {
		return err
	}
	p.tx = tx
	return nil
}

func (p *Postgres) Name() string {
	return p.name
}

// GetConnection implements DataSource.
func (p *Postgres) GetConnection() (Connection, error) {
	conn, err := p.Pool.Acquire(context.Background())
	if err != nil {
		return nil, err
	}
	return &PostgresConnection{
		Conn:         conn,
		dbType:       p.dbType,
		name:         p.name,
		schema:       p.schema,
		queryTimeout: p.queryTimeout,
	}, nil
}

func (c *Postgres) GetSchema() *string { return c.schema }

// GetType implements DataSource.
func (p *Postgres) GetType() DBType {
	return p.dbType
}

// HandleResultWithQuery implements DataSource.
func (p *Postgres) HandleResultWithQuery(context context.Context, query Query, option OptionHandler) (res *ResultConnection, err error) {
	res = NewResultConnection()
	ctx, cancel := withQueryTimeout(context, p.queryTimeout)
	conn, e := p.Pool.Acquire(ctx)

	if e != nil {
		cancel()
		res.AsyncReadResult()
		err = e
		return
	}

	dsRes, e := handleResultWithQuery(ctx, conn.Conn(), query, option)
	if e != nil {
		cancel()
		err = e
		conn.Release()
		return
	}
	res.Metadata = dsRes.Metadata
	go func() {
		defer cancel()
		for val := range dsRes.Result {
			res.Result <- val
		}
		close(res.Result)
		conn.Release()
	}()
	return
}

// HandleArrayWithQuery implements DataSource.
func (p *Postgres) HandleArrayWithQuery(context context.Context, query Query, option OptionHandler) (res []map[string]any, err error) {
	ctx, cancel := withQueryTimeout(context, p.queryTimeout)
	defer cancel()
	conn, err := p.Pool.Acquire(ctx)

	if err != nil {
		return
	}
	defer conn.Release()

	res, err = handleArrayWithQuery(ctx, conn.Conn(), query, option)

	if err != nil {
		return
	}

	return res, nil
}

// HandleSingleWithQuery implements DataSource.
func (p *Postgres) HandleSingleWithQuery(context context.Context, query Query, option OptionHandler) (res map[string]any, ok bool, err error) {
	ctx, cancel := withQueryTimeout(context, p.queryTimeout)
	defer cancel()
	conn, err := p.Pool.Acquire(ctx)

	if err != nil {
		return
	}
	defer conn.Release()

	arr, err := handleArrayWithQuery(ctx, conn.Conn(), query, option)

	if err != nil {
		return
	}

	if len(arr) == 0 {
		return nil, false, nil
	}

	return arr[0], true, nil
}

func replaceQueryParam(query Query) (string, []any) {
	return bindParams(query, "$")
}

func bindParams(query Query, prefix string) (string, []any) {
	arr := make([]any, 0)
	res := query.GetBody()
	param := make(map[string]any)
	for key, val := range *query.GetInput() {
		if strings.Contains(res, ":"+key) {
			param[key] = val
		}
	}
	for key := range *query.GetOutput() {
		if strings.Contains(res, ":"+key) {
			param[key] = ""
		}
	}
	traceQuery(res, &param)
	res = MATCH_PARAM.ReplaceAllStringFunc(res, func(s string) string {
		if strings.HasPrefix(s, ":") && !strings.HasPrefix(s, "::") {
			key := s[1:]
			if val, ok := param[key]; ok {
				switch value := val.(type) {
				case multipart.FileHeader:
					if file, err := value.Open(); err == nil {
						var buf []byte
						file.Read(buf)
						arr = append(arr, buf)
					} else {
						arr = append(arr, "")
					}
				case *multipart.FileHeader:
					if file, err := value.Open(); err == nil {
						var buf []byte
						file.Read(buf)
						arr = append(arr, buf)
					} else {
						arr = append(arr, "")
					}
				case map[string]any:
					if buf, err := json.Marshal(value); err == nil {
						arr = append(arr, string(buf))
					} else {
						arr = append(arr, val)
					}
				case []any:
					if buf, err := json.Marshal(value); err == nil {
						arr = append(arr, string(buf))
					} else {
						arr = append(arr, val)
					}
				default:
					arr = append(arr, val)
				}

			} else {
				arr = append(arr, "")
			}
			return fmt.Sprintf("%s%d", prefix, len(arr))
		}
		return s
	})

	return res, arr
}

func rowToMap(row pgx.Rows) (map[string]any, error) {
	var value map[string]any
	err := row.Scan((*mapRowScanner)(&value))
	return value, err
}

type mapRowScanner map[string]any

func (rs *mapRowScanner) ScanRow(rows pgx.Rows) error {
	values, err := rows.Values()
	if err != nil {
		return err
	}

	*rs = make(mapRowScanner, len(values))
	fields := rows.FieldDescriptions()

	for i := range values {
		desc := fields[i]
		switch (oid.Oid)(desc.DataTypeOID) {
		default:
			(*rs)[string(desc.Name)] = values[i]
		}

	}

	return nil
}

func handleResultWithQuery(context context.Context, conn *pgx.Conn, query Query, option OptionHandler) (*ResultConnection, error) {
	res := NewResultConnection()
	queryStr, args := replaceQueryParam(query)

	rows, err := conn.Query(context, queryStr, args...)

	if err != nil {
		return res, err
	}

	go func() {
		defer rows.Close()
		for rows.Next() {
			if val, err := rowToMap(rows); err == nil {
				res.Result <- val
			}
		}
		close(res.Result)
	}()

	return res, nil
}

func handleArrayWithQuery(context context.Context, conn *pgx.Conn, query Query, option OptionHandler) ([]map[string]any, error) {
	res := make([]map[string]any, 0)
	queryStr, args := replaceQueryParam(query)

	rows, err := conn.Query(context, queryStr, args...)

	if err != nil {
		return res, err
	}
	defer rows.Close()

	for rows.Next() {
		val, err := rowToMap(rows)
		if err != nil {
			return res, err
		}
		res = append(res, val)
	}

	return res, rows.Err()
}

func afterConnect(ctx context.Context, c *pgx.Conn) error {
	c.TypeMap().RegisterType(&pgtype.Type{Name: "UUID", OID: pgtype.UUIDOID, Codec: pgtype.TextCodec{}})
	return nil
}

func NewPostgresConfig(param *share.Config) (config *pgxpool.Config, err error) {
	if url, ok := param.GetString("url"); ok {
		config, err = pgxpool.ParseConfig(url)
		if err != nil {
			return
		}
	} else {
		err = fmt.Errorf("url not found")
		return
	}
	if val, ok := param.GetInt("maxPool"); ok {
		config.MaxConns = int32(val)
	}
	if val, ok := param.GetInt("minPool"); ok {
		config.MinConns = int32(val)
	}
	if val, ok := param.GetString("username"); ok {
		config.ConnConfig.User = val
	}
	if val, ok := param.GetString("password"); ok {
		config.ConnConfig.Password = val
	}
	schema, err := schemaFrom(param)
	if err != nil {
		return nil, err
	}
	if schema != "" {
		config.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
			if err := afterConnect(ctx, c); err != nil {
				return err
			}
			if _, err := c.Exec(ctx, "set search_path = "+schema); err != nil {
				return err
			}
			var exists bool
			if err := c.QueryRow(ctx, "select exists(select 1 from pg_catalog.pg_namespace where nspname = lower($1))", schema).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				return fmt.Errorf("specified schema does not exists")
			}
			return nil
		}
	} else {
		config.AfterConnect = afterConnect
	}
	return
}

func NewPostgres(name string, param *share.Config) (DataSource, error) {
	var (
		config *pgxpool.Config
		err    error
	)
	config, err = NewPostgresConfig(param)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, err
	}
	schema, err := schemaPtr(param)
	if err != nil {
		return nil, err
	}
	return &Postgres{
		Pool:         pool,
		dbType:       PostgresType,
		name:         name,
		param:        param,
		schema:       schema,
		queryTimeout: queryTimeoutFrom(param),
	}, nil
}
