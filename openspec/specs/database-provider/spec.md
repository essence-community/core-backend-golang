# database-provider Specification

## Purpose

Выполнять query через именованный источник Postgres или Oracle и при `core` заполнять временные таблицы авторизации.

## Requirements

### Requirement: Источник и query

Провайдер `database` SHALL открывать источник `db.dataSource`. Без ключа или при ошибке источника инициализация SHALL завершаться ошибкой. На запросе SHALL взять соединение, выполнить тело query и вернуть ряды.

#### Scenario: Нет источника

- **WHEN** в параметрах провайдера нет `db.dataSource` или источник не открывается
- **THEN** инициализация провайдера завершается ошибкой

#### Scenario: Выполнение query

- **WHEN** соединение получено и тело query задано
- **THEN** провайдер возвращает ряды этого query

### Requirement: Режим core

Если `core` истинен, `InitContext` SHALL прочитать хеши `pkg_json_user.f_get_context` для `hash_user`, `hash_user_action` и `hash_user_department`. Для Oracle этот query SHALL содержать `from dual`. Если кэш `hash_user` пуст или хеши разошлись, SHALL записать пользователей во временные таблицы через `pkg_json_user`. Если `core` ложен или не задан, временные таблицы SHALL NOT заполняться.

#### Scenario: core выключен

- **WHEN** `core` не задан
- **THEN** `InitContext` не вызывает `pkg_json_user.f_modify_user`

#### Scenario: Хеши совпали

- **WHEN** `core` истинен и кэш `hash_user` совпадает с контекстом сессии
- **THEN** `f_modify_user` не вызывается

#### Scenario: Нет кэша

- **WHEN** `core` истинен и `LoadCache` для `hash_user` пуст
- **THEN** вызывается `f_modify_user`

### Requirement: Запись pkg_json_user

Postgres SHALL вызывать `select pkg_json_user.<fn>(:json, :hash) as result`. Oracle SHALL вызывать PL/SQL `begin :result := pkg_json_user.<fn>(pc_json => :json, pv_hash => :hash); end;` с выходным параметром `result`. Непустой `cv_error` SHALL завершать `InitContext` ошибкой.

#### Scenario: Oracle

- **WHEN** источник Oracle и нужна запись `f_modify_user`
- **THEN** в базу уходит PL/SQL с `pc_json`, `pv_hash` и OUT `result`

#### Scenario: Postgres

- **WHEN** источник Postgres и нужна запись `f_modify_user`
- **THEN** выполняется `select` функции как `result`
