# Design

## Context

См. proposal.md. `DataSource` и `Connection` уже описаны в `share/db/db.go`. Postgres реализован на `pgxpool` в `postgres.go`. Ветка `OracleType` в `getPlugin` возвращает `nil, nil`, и `AddDataSource` кладёт это в карту. Повторный `GetDataSource` отдаёт пустой источник. Node `OracleDB` берёт `connectString`, `user`, `password`, пул `poolMax`/`poolMin` (5/0) и биндит `:name`.

## Goals / Non-Goals

**Goals:**

- Реализация `DataSource` для Oracle за тем же интерфейсом.
- Ошибка вместо пустого источника.

**Non-Goals:**

- Повторять `prefetchRows`, `partRows`, `maxRows` и `queueTimeout` Node, пока вызывающий код Go их не читает. Поток идёт каналом, как у Postgres.

## Decisions

1. Драйвер `github.com/sijms/go-ora/v2`. Альтернатива `godror` тянет Instant Client и CGO в `share`, а `share` линкуется и в `ungate`, и в каждый `.so`. Чистый Go оставляет один тулчейн.
2. Новый файл `share/db/oracle.go` рядом с `postgres.go`. `getPlugin` вызывает конструктор. `nil, nil` для Oracle и для неизвестного типа заменить на ошибку. В карту писать только непустой источник: проверка в `AddDataSource`, чтобы Postgres с пустым пулом тоже не застрял.
3. Плейсхолдеры `:name` разбирать тем же смыслом, что Postgres (имя из карты входа). Комментарии и строковые литералы не трогать. В Oracle позиционные бинды — `:1`, `:2`; конструктор запроса перенумеровывает имена и передаёт аргументы по порядку.
4. `queryTimeout` — `context.WithTimeout` вокруг вызова, если ключ задан. Пул: `poolMax` по умолчанию 5, `poolMin` по умолчанию 0.
5. Лог ошибок драйвера — `zap.L()` только если ошибка не возвращается наверх. Ошибка открытия пула возвращается.

## Risks / Trade-offs

- [go-ora расходится с node-oracledb на редких типах] → первый срез покрывает скаляры, которые уже проходят через `map[string]any` у Postgres. Курсоры и LOB — отдельный change, когда появится провайдер Oracle.
- [Живой Oracle в `go test` нет] → тест без сети: ошибка без `connectString`, отказ писать nil в карту, разбор `:name`. Ping и выборка — вручную на стенде, в задачу теста не входят.

## Migration Plan

Источник с `type: oracle` начинает открываться. Неверный конфиг, который раньше молча давал nil, теперь даёт ошибку на первом `GetDataSource`. Это и есть исправление.

## Open Questions

Нет.
