# Design

## Context

См. proposal.md. Auth идёт через `AuthProviderPlugin`: `ProcessAuth`, `AfterSessionInit`, `Init`. Обычный провайдер — `ProcessSingle` и `ProcessStream`. Каталог пользователей — `SessionStore.SaveUser` / `LoadUser`. Тип источника — `db.DataSource.GetType()` (`PostgresType`, `OracleType`). Образец auth — `plugins/core_auth_pg_auth_provider`.

## Goals / Non-Goals

**Goals:**

- Десять плагинов и ветка Oracle в `core_auth_pg` по спекам этого change.

**Non-Goals:**

- Режимы `core` / `old` у `database_provider`. Кластер и TypeORM. Глобалы `lodash` и `moment` из Node-парсера.

## Decisions

1. Модуль на плагин, строка в `go.work`. Auth: `NewNullInitAuthProviderPlugin`. Остальные: `NewNullInitProviderPlugin`. Имя в `var Plugin` — из proposal. Один модуль на все прокси отвергнут: в YAML это разные записи.
2. Ветка Oracle остаётся в `plugins/core_auth_pg_auth_provider`. `GetType() == OracleType` — query и `SaveUser` из `t_user`. Postgres — без изменений. Отдельный `core_auth_oracle` дублирует сессию и параметры.
3. Basic, Bearer и гость — в `AfterSessionInit`, как у `core_auth_pg`. Редирект — `error_gate.REDIRECT_MESSAGE`. Каталог при `Init` — `SaveUser`, не своя таблица.
4. HTTP — `net/http` в модуле прокси. gRPC — `google.golang.org/grpc` и `proto` только в `grpc_transform_proxy`. LDAP — клиент в `ad_auth` и `pko_auth`. Redis — клиент только в `redis`. SOAP `getDataEx` по WSDL `urlWSDL` — только в `auth_crm_ws`. NSI — HTTP GET query шлюза, как `JsonGateCaller`. Общий клиент в `share` не заводить.
5. Тело query у `redis`, `rest_transform_proxy` и `grpc_transform_proxy`, поля `resultParse`, `resultRowParse`, `breakResult` и `checkServerIdentity` — JS-выражение. Вычисление — QuickJS в `share`: скрипт `result = (тело)`, как `esprima.parseScript` в Node. В глобалы — вход запроса (`jt_in_param`, заголовки, метод, параметры провайдера) и, для разбора ответа, текущие строки. Интерпретатор на esprima не писать. Неизвестный идентификатор — ошибка выражения, не подстановка его имени.
6. Keycloak и token bearer ходят на token endpoint из `grantManagerConfig` (`realmUrl`, `clientId`, `secret`). Роли читаются из claims токена. Библиотека `keycloak-connect` не нужна. Секрет и пароль в лог не писать. Лог — `context.Logger`.
7. Файлы multipart провайдеры берут из `Params["files"]`, как data-плагины. Разбор multipart в `ungate` не меняется.
8. `proxy_transparent` и не-JSON ответы `rest_essence_proxy` пишут байты в `context` ответа и возвращают результат с признаком обрыва цепочки, если такой признак уже есть у `share.Result`. Иначе — ошибка `ABORT_PROCESSING_ERROR` после записи тела. Не вводить новый тип результата.

## Risks / Trade-offs

- [Выражение зовёт `lodash` или `moment`] → ошибка QuickJS. Глобал добавлять, когда такой текст встретится.
- [WSDL CRM снаружи процесса] → старт `auth_crm_ws` падает, если `urlWSDL` недоступен.
- [LDAP и сертификат ПКО] → 401, если заголовка `forwarded-ssl-client-m-serial` нет. Это поведение Node.

## Migration Plan

Плагины не в YAML — поведение шлюза прежнее. Откат — убрать записи провайдеров. Ветка Oracle в `core_auth_pg` молчит, пока тип источника не `oracle`.

## Open Questions

Нет.
