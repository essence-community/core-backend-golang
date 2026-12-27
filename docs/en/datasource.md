# Data sources

Data sources are declared in the config root as a `dataSource` list. Plugins refer to a name: `parameter.db.dataSource`, `sessionStore.db.dataSource`, or `shedlock.db.dataSource`.

A source is created on first use and cached by name. A record with `disable: true` is skipped. An unknown name is error `Not found data source`. Postgres and Oracle are supported. String fields of a source may contain a config macro in [`text/template`](https://pkg.go.dev/text/template) syntax, for example `"{{ .server.port }}"`.

Working example: `example/application.yaml`.

## Common fields

| Key | Required | Description |
| --- | --- | --- |
| `name` | yes | Name referenced by plugins |
| `type` | yes | `postgresql`, `postgres`, or `oracle` |
| `disable` | no | Do not create the source |
| `schema` | no | Schema. Identifier: letter or `_`, then letters, digits, `_`, `$`, `#` |

An empty `schema` is not applied. An invalid name is error `invalid schema`.

## Postgres

| Key | Description |
| --- | --- |
| `url` | Required URL, for example `postgres://localhost:9021/core?sslmode=disable` |
| `username` | User, overrides the URL |
| `password` | Password, overrides the URL |
| `maxPool` | Pool max connections |
| `minPool` | Pool min connections |
| `queryTimeout` | Query timeout: a number is seconds, a unit string (`30s`, `5m`, `1h`) is a duration. Empty, missing, or 0 means no limit |

If `schema` is set, each connection runs `set search_path`. The schema must exist in `pg_catalog.pg_namespace`. UUID is read as text.

If `queryTimeout` is set and greater than zero, the query runs with a context timeout. `LISTEN` does not get this timeout.

`LISTEN` on channel `events` is available only for Postgres.

## Oracle

| Key | Default | Description |
| --- | --- | --- |
| `connectString` | | Required connect string: `host:port/service` or URL `oracle://...` |
| `user` | | User, if `connectString` has no `://` scheme |
| `password` | | Password |
| `poolMax` | 5 | Max open connections |
| `poolMin` | 0 | Max idle connections |
| `queryTimeout` | | Query timeout: a number is seconds, a unit string (`30s`, `5m`, `1h`) is a duration. Empty, missing, or 0 means no limit |

If `connectString` has no `://`, the DSN is `oracle://user:password@connectString`. The pool is pinged on create. If `schema` is set, the connection runs `ALTER SESSION SET CURRENT_SCHEMA`. If `queryTimeout` is set and greater than zero, the query runs with a context timeout.

The Oracle user key is `user`, not `username`.

## Who uses the source name

| Place | Key |
| --- | --- |
| Providers `database`, `integration`, `core_auth`, `pko_auth` | `parameter.db.dataSource` |
| Contexts `essence`, `integration_context` | `parameter.db.dataSource` |
| Context `probe` | lists `startupDataSource`, `readinessDataSource`, `livenessDataSource` |
| Events `core_*`, `check_essence_update` | `parameter.db.dataSource` |
| Context `sessionStore` | `sessionStore.db.dataSource` |
| Scheduler `shedlock` | `shedlock.db.dataSource` |

The source type selects SQL and behaviour: `core_auth` distinguishes Postgres and Oracle; localization and page-history events require Postgres. `shedlock` also requires Postgres. Section fields: [`docs/en/README.md`](README.md#shedlock).

## Example

```yaml
dataSource:
  - name: core
    type: postgresql
    url: postgres://localhost:9021/core?sslmode=disable
    username: s_su
    password: s_su
    schema: s_mt
    maxPool: 20
    minPool: 1
  - name: core_session
    type: postgresql
    url: postgres://localhost:9021/core_session?sslmode=disable
    username: s_su
    password: s_su
    schema: public
  - name: core_ora
    type: oracle
    connectString: localhost:1521/ORCL
    user: s_su
    password: s_su
    schema: S_MT
    poolMax: 5
    queryTimeout: 30

plugin:
  provider:
  - name: meta
    plugin: database
    context: essence
    parameter:
      db:
        dataSource: core
```
