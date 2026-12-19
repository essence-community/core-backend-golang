# Proposal

## Why

В `providers` форка есть auth- и HTTP/gRPC-провайдеры, которых нет в `plugins/`. Запрос с таким именем провайдера некуда направить. Пары Postgres/Oracle уже сведены в один плагин по типу источника: `database_provider` и `integration_context`. Учётная запись Oracle в этот ряд не входит: `core_auth_pg` знает только Postgres.

## What Changes

- Десять модулей в `plugins/`, запись в `go.work`, экспорт `var Plugin`. Имена в YAML: `ad_auth`, `pko_auth`, `keycloak_auth`, `token_bearer_auth`, `auth_crm_ws`, `redis`, `proxy_transparent`, `rest_essence_proxy`, `rest_transform_proxy`, `grpc_transform_proxy`.
- Auth-плагины — тип Auth. Остальные — тип Provider. Источник БД только `share/db` по `db.dataSource`.
- `plugins/core_auth_pg_auth_provider` ветвится по типу источника: `postgres` / `postgresql` — текущее поведение, `oracle` — вход по query и прогрев пользователей из `t_user`. Отдельный модуль `core_auth_oracle` не заводить.
- Тело query у `redis`, `rest_transform_proxy` и `grpc_transform_proxy`, а также `resultParse`, `resultRowParse` и `checkServerIdentity`, выполняется как JS-выражение в QuickJS. Вызов один, в `share`.

## Capabilities

### New Capabilities

- `ad-auth`: вход через LDAP, действия из групп, Basic и пароль nginx GSS
- `pko-auth`: сначала учётка Postgres, иначе LDAP и сверка серийного номера сертификата
- `keycloak-auth`: пароль, Bearer/Basic и callback Keycloak, редирект на логин
- `token-bearer-auth`: Bearer/Basic и пароль через token endpoint, без редиректа на логин при отсутствии сессии у query
- `crm-ws-auth`: вход и справочники через CRM WS, ссылки CRM и NSI
- `redis-provider`: команда Redis из текста query
- `transparent-proxy`: тот же запрос на другой шлюз, разбор JSON-ответа шлюза
- `rest-essence-proxy`: HTTP на `defaultGateUrl` плюс имя query
- `rest-transform-proxy`: HTTP по конфигу из текста query
- `grpc-transform-proxy`: вызов метода из proto по конфигу из текста query

### Modified Capabilities

- `postgres-account-auth`: при типе источника `oracle` вход только по query и прогрев `t_user`; Basic, Token и гость остаются веткой Postgres

## Impact

- Новые модули `plugins/<name>`, правка `plugins/core_auth_pg_auth_provider`, `go.work`. Загрузчик `ungate` и `share/plugin` не меняются.
- LDAP, HTTP и gRPC — зависимости только модулей этих плагинов. QuickJS — зависимость `share`.
- Предположение: `PostgreSQLDb` и `OracleDb` уже закрыты `plugins/database_provider` и `share/db` (тип источника). `CorePGIntegration` и `CoreOracleIntegration` уже закрыты `integration-context`.

## Вне скоупа

- Уже есть: `database_provider`, `mock_auth`, `core_auth_pg` для Postgres, `essence_context`, `integration_context`.
- Режимы `core` и `old`, `preExecuteSql` и `postExecuteSql` у `PostgreSQLDb` и `OracleDb`. Поиск `t_query` и `wd_sqlstore` внутри провайдера: в Go тело query готовит контекст.
- Свой пул Oracle внутри auth. Источник — именованный `db.dataSource`.
- Кэш пользователей TypeORM, `addUser` по кластеру, admin-консоль Keycloak (`adminPathParam`).
- Повтор `ORA-04061` с новым соединением. Ошибка драйвера уходит вызывающему.
- Второй логгер, ORM, новый тип плагина.
