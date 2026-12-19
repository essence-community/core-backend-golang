package db

import (
	"context"
	"fmt"
	"regexp"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

var channelName = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

// Listener держит LISTEN и закрывается по запросу.
type Listener interface {
	Close() error
}

type pgListener struct {
	cancel context.CancelFunc
	conn   *pgxpool.Conn
	once   sync.Once
}

func (l *pgListener) Close() error {
	l.once.Do(func() {
		l.cancel()
		if l.conn != nil {
			l.conn.Release()
		}
	})
	return nil
}

// listenOpen подменяется в тесте. Боевой путь открывает соединение Postgres.
var listenOpen = openPostgresListen

// Listen подписывает источник Postgres на канал и отдаёт текст уведомления.
// Источник не Postgres этот вызов не получает и возвращает ошибку.
func Listen(ds DataSource, channel string, onNotify func(payload string), onError func(error)) (Listener, error) {
	if ds == nil || ds.GetType() != PostgresType {
		return nil, fmt.Errorf("listen requires postgres data source")
	}
	if !channelName.MatchString(channel) {
		return nil, fmt.Errorf("listen channel %s", channel)
	}
	return listenOpen(ds, channel, onNotify, onError)
}

func openPostgresListen(ds DataSource, channel string, onNotify func(payload string), onError func(error)) (Listener, error) {
	pg, ok := ds.(*Postgres)
	if !ok || pg.Pool == nil {
		return nil, fmt.Errorf("listen requires postgres data source")
	}
	ctx, cancel := context.WithCancel(context.Background())
	conn, err := pg.Pool.Acquire(ctx)
	if err != nil {
		cancel()
		return nil, err
	}
	if _, err = conn.Exec(ctx, "LISTEN "+channel); err != nil {
		conn.Release()
		cancel()
		return nil, err
	}
	l := &pgListener{cancel: cancel, conn: conn}
	go func() {
		for {
			n, err := conn.Conn().WaitForNotification(ctx)
			if err != nil {
				if ctx.Err() == nil && onError != nil {
					onError(err)
				}
				return
			}
			if onNotify != nil {
				onNotify(n.Payload)
			}
		}
	}()
	return l, nil
}
