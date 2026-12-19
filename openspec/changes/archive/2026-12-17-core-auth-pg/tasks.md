# Tasks

## 1. plugins/core_auth_pg_auth_provider

- [x] 1.1 Модуль `plugins/core_auth_pg_auth_provider`, `replace share`, строка в `go.work`, `var Plugin` типа Auth. `Init` требует `db.dataSource`. Проверка: `go test` в модуле — нет ключа даёт ошибку `Init`.
- [x] 1.2 `ProcessAuth`: строка с `ck_id` и `json` (`ca_actions` строкой или объектом) создаёт сессию нужной длительности; пустой результат — 401. Проверка: тест с подставным источником, `sessionDuration: 1h` и пустой параметр (30 минут).
- [x] 1.3 `AfterSessionInit`: Basic, Token, уже существующая сессия, гость при `connect_guest=true`. Проверка: тесты этих четырёх веток, пароль и токен не попадают в поля ошибки. `go test` в `plugins/core_auth_pg_auth_provider`.
