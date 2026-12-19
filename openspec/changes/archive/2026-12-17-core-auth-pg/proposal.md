# Proposal

## Why

Единственный auth-плагин в Go — `mock_auth_provider`: он сверяет логин и пароль со списком в YAML. Node `CoreAuthPG` поднимает сессию из Postgres (`pkg_json_account.f_get_user`), из заголовка `Authorization` и из гостевой учётки.

## What Changes

- Новый модуль `plugins/core_auth_pg_auth_provider`, тип Auth, запись в `go.work`. Источник только `share/db`.
- `action=auth`: выполнить тело query контекста. Строка с `ck_id` становится сессией, `ca_actions` из `json` — список действий. Пустой `ck_id` — отказ 401.
- Если сессии ещё нет: `Authorization: Basic` и `Authorization: Token` ищут учётку тем же вызовом `f_get_user`. `connect_guest=true` при заданном `guestAccount` открывает сессию этого идентификатора без пароля.
- Длительность сессии берётся из параметра плагина. Если его нет — 30 минуты, как запасной TTL хранилища сессий.

## Capabilities

### New Capabilities

- `postgres-account-auth`: сессия по учётке Postgres, Basic, Token и гостю

### Modified Capabilities

## Impact

- Новый плагин `plugins/core_auth_pg_auth_provider`.
- `mock_auth_provider` не удалять.
- Параметры: `db.dataSource` (как у `essence_context`), `guestAccount`, `sessionDuration`.

## Вне скоупа

- `addedExternal` и рассылка `addUser` по кластеру. В Go нет IPC нод.
- `LISTEN/NOTIFY` и локальный кэш пользователей TypeORM из `init` Node.
- KeyCloak, TokenBearer, AdAuth, PKOAuth, AuthCrmWs.
- Ветка `HandleProvider`, где `AuthAction` у обычного провайдера возвращает `Not implemented`. Auth идёт через `HandleAuthProvider`.
