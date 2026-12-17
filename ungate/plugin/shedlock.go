package plugin

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"share"
	"share/db"
	"strings"
	"time"

	"go.uber.org/zap"
)

// ponytail: idField must be UNIQUE. Without it Postgres rejects ON CONFLICT and the job does not run.
var shedIdent = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)?$`)

type shedLock struct {
	ds         db.DataSource
	dsName     string
	sql        string
	releaseSQL string
	name       string
	host       string
	interval   time.Duration
}

func parseShedLock(name string, conf *share.Config) (*shedLock, error) {
	block, ok := conf.GetConfig("shedlock")
	if !ok {
		return nil, nil
	}
	dsName, ok := block.GetString("db.dataSource")
	if !ok || dsName == "" {
		return nil, fmt.Errorf("shedlock db.dataSource")
	}
	table, ok := block.GetString("table")
	if !ok || table == "" {
		return nil, fmt.Errorf("shedlock table")
	}
	idField, ok := block.GetString("idField")
	if !ok || idField == "" {
		return nil, fmt.Errorf("shedlock idField")
	}
	hostField, ok := block.GetString("hostField")
	if !ok || hostField == "" {
		return nil, fmt.Errorf("shedlock hostField")
	}
	dateField, ok := block.GetString("dateField")
	if !ok || dateField == "" {
		return nil, fmt.Errorf("shedlock dateField")
	}
	interval := 5 * time.Minute
	if raw, ok := block.GetString("lockInterval"); ok && raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return nil, fmt.Errorf("shedlock lockInterval: %w", err)
		}
		interval = d
	}
	sql, releaseSQL, err := shedLockSQL(table, idField, hostField, dateField)
	if err != nil {
		return nil, err
	}
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "ungate"
	}
	return &shedLock{
		dsName:     dsName,
		sql:        sql,
		releaseSQL: releaseSQL,
		name:       name,
		host:       host,
		interval:   interval,
	}, nil
}

func (l *shedLock) open() error {
	ds, err := db.GetDataSourceManager().GetDataSource(l.dsName)
	if err != nil {
		return err
	}
	if ds.GetType() != db.PostgresType {
		return fmt.Errorf("shedlock supports postgres")
	}
	l.ds = ds
	return nil
}

func (l *shedLock) run(fn func()) {
	if l == nil {
		fn()
		return
	}
	ok, err := l.acquire(context.Background())
	if err != nil {
		zap.L().Error("shedlock", zap.String("name", l.name), zap.Error(err))
		return
	}
	if !ok {
		return
	}
	defer l.release()
	fn()
}

func (l *shedLock) acquire(ctx context.Context) (bool, error) {
	conn, err := l.ds.GetConnection()
	if err != nil {
		return false, err
	}
	defer conn.Release()
	q := db.NewQuery(l.sql)
	q.SetIsNeedSession(false)
	q.SetInput(map[string]any{
		"id":   l.name,
		"host": l.host,
		"secs": int64(l.interval.Seconds()),
	})
	_, ok, err := conn.HandleSingleWithQuery(ctx, q, db.OptionHandler{})
	return ok, err
}

func (l *shedLock) release() {
	conn, err := l.ds.GetConnection()
	if err != nil {
		zap.L().Error("shedlock release", zap.String("name", l.name), zap.Error(err))
		return
	}
	defer conn.Release()
	q := db.NewQuery(l.releaseSQL)
	q.SetIsNeedSession(false)
	q.SetInput(map[string]any{
		"id":   l.name,
		"host": l.host,
	})
	if _, _, err = conn.HandleSingleWithQuery(context.Background(), q, db.OptionHandler{}); err != nil {
		zap.L().Error("shedlock release", zap.String("name", l.name), zap.Error(err))
	}
}

func shedLockSQL(table, idField, hostField, dateField string) (string, string, error) {
	t, err := quoteIdent(table)
	if err != nil {
		return "", "", err
	}
	id, err := quoteIdent(idField)
	if err != nil {
		return "", "", err
	}
	host, err := quoteIdent(hostField)
	if err != nil {
		return "", "", err
	}
	date, err := quoteIdent(dateField)
	if err != nil {
		return "", "", err
	}
	acquire := fmt.Sprintf(`INSERT INTO %s AS t (%s, %s, %s)
VALUES (:id, :host, now())
ON CONFLICT (%s) DO UPDATE
SET %s = EXCLUDED.%s, %s = now()
WHERE t.%s < now() - (:secs * interval '1 second')
   OR t.%s = EXCLUDED.%s
RETURNING t.%s`, t, id, host, date, id, host, host, date, date, host, host, id)
	release := fmt.Sprintf(`DELETE FROM %s WHERE %s = :id AND %s = :host`, t, id, host)
	return acquire, release, nil
}

func quoteIdent(name string) (string, error) {
	if !shedIdent.MatchString(name) {
		return "", fmt.Errorf("shedlock name %q", name)
	}
	parts := strings.Split(name, ".")
	for i, p := range parts {
		parts[i] = `"` + p + `"`
	}
	return strings.Join(parts, "."), nil
}
