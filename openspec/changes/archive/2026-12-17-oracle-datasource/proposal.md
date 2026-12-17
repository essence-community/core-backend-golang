# Proposal

## Why

`share/db` объявляет тип `oracle`, но `getPlugin` для него возвращает `nil` без ошибки. Провайдер и контекст не могут открыть источник, который в Node обслуживает `OracleDB` (`connectString`, пул, именованные параметры).

## What Changes

- Модуль `share`: источник `DataSource` / `Connection` для Oracle с тем же контрактом, что у Postgres (`Ping`, транзакция, один ряд, массив, поток).
- Конфиг источника: `connectString`, `user`, `password`, размеры пула и таймаут запроса. Плейсхолдеры `:name` и карта входа query те же, что у Postgres.
- Ошибка создания (нет строки подключения, пул не открылся) возвращается вызывающему. В менеджер не попадает пустой источник.
- Неверный `type` тоже возвращает ошибку, а не `nil`.

## Capabilities

### New Capabilities

- `oracle-datasource`: выполнение query через источник Oracle в `share/db`

### Modified Capabilities

## Impact

- `share/db` (`getPlugin`, новый файл рядом с `postgres.go`).
- Зависимость: чистый Go-драйвер `github.com/sijms/go-ora/v2`. Instant Client и CGO не нужны, иначе все `.so` придётся собирать с CGO.
- `plugins/database_provider` уже вызывает `DataSource` и менять его не требуется.

## Вне скоупа

- Провайдеры `OracleDb`, `CoreAuthOracle`, `CoreOracleIntegration` и контекст `CoreOracleIntegrationContext`.
- Отдельный уровень лога драйвера (`lvl_logger` в Node). Уровень остаётся `server.loggerLevel`.
- Смена формата конфига Postgres.
