# Design

## Context

См. proposal.md. Интерфейс — `AuthProviderPlugin`. Mock создаёт сессию через `SessionStore.CreateSession` и кладёт действия в `Session.Action`. `AfterSessionInit` вызывается из `ungate/http/ctrl/context.go` после загрузки сессии, `ProcessAuth` — из `HandleAuthProvider`. У mock `AfterSessionInit` пустой (встроенный null).

В Node два входа. `processAuth` выполняет query контекста. `afterSession` при пустой сессии разбирает `Authorization` и гостя и сам вызывает `f_get_user`.

## Goals / Non-Goals

**Goals:**

- Плагин `plugins/core_auth_pg_auth_provider` на `share/db`, без своего пула.

**Non-Goals:**

- Кластер, NOTIFY, другие auth-провайдеры.

## Decisions

1. Каркас как у `mock_auth_provider`: `var Plugin = plugin.NewNullInitAuthProviderPlugin(...)`, свой тип встраивает null и перекрывает `Init`, `ProcessAuth`, `AfterSessionInit`.
2. `Init` берёт `db.dataSource` так же, как `essence_context`. Нет ключа или источник не открылся — ошибка `Init`.
3. `ProcessAuth` выполняет `context.Query` через соединение, которое контекст уже положил, иначе через `dataSource`. Первая строка: `ck_id`, `json` (объект или строка JSON). `ca_actions` привести к `[]string`. Нет строки — `error_gate.AUTH_UNAUTHORIZED`.
4. `AfterSessionInit`: если `context.Session != nil`, выйти. Иначе заголовок, затем гость. Basic и Token собирают параметры `cv_login`/`cv_password` или `cv_token` и выполняют тот же SQL, что константа `QUERY` в `CoreAuthPg.ts` (`pkg_json_account.f_get_user`). Гость не ходит в базу за паролем: `CreateSession(guestAccount, ...)`.
5. `sessionDuration` разбирать через `share/utils.ParseDuration`. Пусто — `30 * time.Minute`.
6. Пароль и токен в лог не писать. Отказ логировать на стороне HTTP, здесь вернуть ошибку.

## Risks / Trade-offs

- [SQL `f_get_user` зашит, как в Node] → вынести в константу рядом с плагином. Менять текст только вместе с пакетом `pkg_json_account`.
- [json может быть строкой или объектом] → разобрать оба варианта, как Node.

## Migration Plan

Плагин не подхватывается, пока его нет в `plugin.auth`. Mock остаётся. Откат — убрать запись из YAML.

## Open Questions

Нет.
