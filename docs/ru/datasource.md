# Источники данных

Источники объявляются в корне конфига списком `dataSource`. Плагины ссылаются на имя: `parameter.db.dataSource`, `sessionStore.db.dataSource` или `shedlock.db.dataSource`.

Источник создаётся при первом обращении и кэшируется по имени. Запись с `disable: true` пропускается. Неизвестное имя — ошибка `Not found data source`. Поддерживаются Postgres и Oracle. Строковые поля источника могут содержать макрос конфига синтаксиса [`text/template`](https://pkg.go.dev/text/template), например `"{{ .server.port }}"`.

Рабочий пример: `example/application.yaml`.

## Общие поля

| Ключ | Обязательный | Описание |
| --- | --- | --- |
| `name` | да | Имя, на которое ссылаются плагины |
| `type` | да | `postgresql`, `postgres` или `oracle` |
| `disable` | нет | Не создавать источник |
| `schema` | нет | Схема. Идентификатор: буква или `_`, дальше буквы, цифры, `_`, `$`, `#` |

Пустая `schema` не применяется. Недопустимое имя — ошибка `invalid schema`.

## Postgres

| Ключ | Описание |
| --- | --- |
| `url` | Обязательный URL, например `postgres://localhost:9021/core?sslmode=disable` |
| `username` | Пользователь, перекрывает URL |
| `password` | Пароль, перекрывает URL |
| `maxPool` | Максимум соединений пула |
| `minPool` | Минимум соединений пула |
| `queryTimeout` | Таймаут запроса: число — секунды, строка с единицей (`30s`, `5m`, `1h`). Пусто, нет ключа или 0 — без ограничения |

Если задана `schema`, на каждом соединении выполняется `set search_path`. Схема должна существовать в `pg_catalog.pg_namespace`. UUID читается как текст.

Если `queryTimeout` задан и больше нуля, запрос идёт с `context` timeout. `LISTEN` таймаут не получает.

`LISTEN` канала `events` доступен только для Postgres.

## Oracle

| Ключ | По умолчанию | Описание |
| --- | --- | --- |
| `connectString` | | Обязательная строка подключения: `host:port/service` или URL `oracle://...` |
| `user` | | Пользователь, если в `connectString` нет схемы `://` |
| `password` | | Пароль |
| `poolMax` | 5 | Максимум открытых соединений |
| `poolMin` | 0 | Максимум простаивающих соединений |
| `queryTimeout` | | Таймаут запроса: число — секунды, строка с единицей (`30s`, `5m`, `1h`). Пусто, нет ключа или 0 — без ограничения |

Если `connectString` без `://`, собирается DSN `oracle://user:password@connectString`. При создании пула выполняется ping. Если задана `schema`, на соединении выполняется `ALTER SESSION SET CURRENT_SCHEMA`. Если `queryTimeout` задан и больше нуля, запрос идёт с `context` timeout.

Ключ пользователя Oracle — `user`, не `username`.

## Кто использует имя источника

| Место | Ключ |
| --- | --- |
| Провайдер `database`, `integration`, `core_auth`, `pko_auth` | `parameter.db.dataSource` |
| Контекст `essence`, `integration_context` | `parameter.db.dataSource` |
| Контекст `probe` | списки `startupDataSource`, `readinessDataSource`, `livenessDataSource` |
| События `core_*`, `check_essence_update` | `parameter.db.dataSource` |
| `sessionStore` контекста | `sessionStore.db.dataSource` |
| `shedlock` планировщика | `shedlock.db.dataSource` |

Тип источника выбирает SQL и поведение: `core_auth` различает Postgres и Oracle, события локализации и истории страниц требуют Postgres. `shedlock` тоже требует Postgres. Поля секции: [`docs/ru/README.md`](README.md#shedlock).

## Пример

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
