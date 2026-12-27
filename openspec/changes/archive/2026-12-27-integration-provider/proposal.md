# Proposal

## Why

В Node провайдеры `CorePGIntegration` и `CoreOracleIntegration` выполняют одну цепочку интерфейса и отличаются источником. Контекст `integration_context` уже сводит пару контекстов. Без провайдера шлюз не выполняет `cc_request`, внешний вызов и `cc_response`.

## What Changes

- Один модуль `plugins/integration_provider`, запись в `go.work`, экспорт `var Plugin` типа Provider. Имя в YAML: `integration`.
- Источник — `db.dataSource`. Postgres и Oracle выбирают обход `s_it.t_interface` по типу соединения.
- `InitContext` читает цепочку. Шаги идут от интерфейса к родителям: `cc_request`, разбор `result`, внешний вызов, `cc_response`.
- Параметры: `db.dataSource`, `proxy`, `timeout`. Описание в `params.go`.
- Скрипты `scripts/node_config_to_application.py` и `.js` переводят оба имени Node и имена пакетов в `integration`, выносят БД в `dataSource`.
- Документация `docs/ru` и `docs/en`: плагин, индексы, `datasource`.

## Capabilities

### New Capabilities

- `integration-provider`: цепочка интерфейса, внешний вызов и выбор SQL по типу источника

### Modified Capabilities

## Impact

- Новый модуль `plugins/integration_provider`, строка в `go.work`, `COPY` в `Dockerfile`.
- `ungate`, `share/plugin` и `share/db` не меняются.
- HTTP — `net/http` внутри модуля.

## Вне скоупа

- Контекст `integration_context`: поиск интерфейса и подготовка тела query.
- Отдельные модули `core_pg_integration` и `core_oracle_integration`.
- Проверка HTTP-статуса внешнего ответа: Node принимает любой статус.
- `Destroy` не закрывает общий источник.
