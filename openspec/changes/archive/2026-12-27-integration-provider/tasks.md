# Tasks

## 1. plugins/integration_provider

- [x] 1.1 Модуль `plugins/integration_provider`, `replace share`, строка в `go.work`, `COPY` в `Dockerfile`, `var Plugin` типа Provider с именем `integration`. Конструктор требует `db.dataSource` и тип postgres или oracle. `ParamsInfo`: `db.dataSource`, `proxy`, `timeout`. Проверка: `go test` в модуле.
- [x] 1.2 `InitContext` читает цепочку: обход из тела query или по типу источника, строка `auth` из metadata. Пустая выборка — `NOTFOUND_QUERY`. Проверка: `go test` с подставным соединением на обе ветки SQL.
- [x] 1.3 Шаги `cc_request` / `cc_response`, поток без `result`, `cv_error` и внешний вызов. Проверка: `go test` в модуле с подставным HTTP.

## 2. scripts

- [x] 2.1 Оба скрипта переводят `CorePGIntegration`, `CoreOracleIntegration` и имена пакетов в `integration`, выносят подключение в `dataSource`, оставляют `proxy` и `timeout`. Проверка: `python3 -m py_compile` и `node --check`.

## 3. docs

- [x] 3.1 `docs/ru/plugins/integration.md`, `docs/en/plugins/integration.md`, индексы и оба файла `datasource`.
