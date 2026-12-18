# Proposal

## Why

В Node контексты интеграции Postgres и Oracle отличаются только источником и тем, какое тело query уходит провайдеру. Два плагина для этого лишние: тип источника уже есть в `share/db`.

## What Changes

- Один модуль `plugins/integration_context`, запись в `go.work`, экспорт `var Plugin` типа Context. Имя в YAML: `integration_context`.
- `InitContext` ищет строку `t_interface` по имени query без учёта регистра. `ck_id` в снимке — в нижнем регистре. `ProviderName` из `ck_d_provider`. Действие по `ck_d_interface`, только если параметр `action` не передан или действие `auth`: `select` и `streamselect` → `sql`, `dml` и `streamdml` → `dml`, `auth` → `auth`, `file` и `file_download` → `file`, `upload` и `file_upload` → `upload`, иначе `sql`.
- Сессия нужна, если `ck_d_interface` не `auth`. Для остальных типов без действия `auth` строковый `cn_action` должен входить в `Session.Action`, иначе `AUTH_DENIED`. Нет строки — `NOTFOUND_QUERY`. Ошибка источника не подменяется. Успех не возвращает готовый результат. Строка лежит в metadata `interface`.
- Тело query у обоих типов одно и то же по смыслу. Кроме попадания в снимок строки `auth`, это обход `s_it.t_interface` от `ck_id` вверх по `ck_parent`. Postgres — рекурсивный CTE, Oracle — `START WITH` / `CONNECT BY`. Для `auth` из снимка тело равно `cc_request`. Промах и `disableCache` пишут обход даже для `auth`. Другой тип источника — ошибка инициализации.
- Без `disableCache` (по умолчанию кэш включён) `Init` снимает `t_interface` в память. Промах дописывает строку. `disableCache: true` читает одну строку на вызов. `Init(reload=true)` перечитывает снимок.

## Capabilities

### New Capabilities

- `integration-context`: поиск интерфейса, доступ и тело query по типу источника

### Modified Capabilities

## Impact

- Новый модуль `plugins/integration_context`, строка в `go.work`. `ungate`, `share/plugin` и `share/db` не меняются.
- Снимок в памяти. sqlite и TypeORM не добавлять.
- Change `pg-integration-context` и `oracle-integration-context` этим заменяются.

## Вне скоупа

- Провайдеры `CorePGIntegration` и `CoreOracleIntegration`: выполнение `cc_request` / `cc_response` и HTTP шага. Обход родителей готовит контекст.
- `extraOutParams` и `metaData.in_params`.
- `essence_context`, `probe_context`.
- `Destroy` не закрывает общий источник.
