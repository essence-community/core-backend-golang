# Tasks

## 1. plugins/core_auth_pg_auth_provider

- [x] 1.1 Ветка `GetType() == OracleType`: query входа, 401 без `ck_id`, `UNSUPPORTED_METHOD` не на `auth`, `SaveUser` из `t_user` и ролей. Basic, Token и гость на Oracle не создают сессию. Postgres без изменений. Проверка: `go test` в модуле.

## 2. plugins/ad_auth_auth_provider

- [x] 2.1 Модуль, `go.work`, Auth `ad_auth`. Bind, группы в действия, Basic и пароль `bogus_auth_gss_passwd`, каталог в `Init`. Чужое действие — `UNSUPPORTED_METHOD`. Проверка: `go test` в модуле с подставным LDAP, без сети.

## 3. plugins/pko_auth_auth_provider

- [x] 3.1 Модуль, `go.work`, Auth `pko_auth`. Строка query создаёт сессию без LDAP. Пустая выборка сверяет серийный номер сертификата с `forwarded-ssl-client-m-serial`. Каталог из `s_at.t_account`. Проверка: `go test` в модуле с подставными источником и LDAP.

## 4. plugins/keycloak_auth_auth_provider

- [x] 4.1 Модуль, `go.work`, Auth `keycloak_auth`. Пароль и Bearer создают сессию, пустой пароль и протухшая пара токенов дают `REDIRECT_MESSAGE`, чужая сессия не сбрасывается. Проверка: `go test` в модуле с подставным token endpoint.

## 5. plugins/token_bearer_auth_auth_provider

- [x] 5.1 Модуль, `go.work`, Auth `token_bearer_auth`. Пароль и Bearer создают сессию, тот же хеш токена сессию не пересоздаёт, нет сессии у защищённого query — `REQUIRED_AUTH`. Проверка: `go test` в модуле с подставным token endpoint.

## 6. plugins/auth_crm_ws_auth_provider

- [x] 6.1 Модуль, `go.work`, Auth `auth_crm_ws`. `queryAuth` даёт сессию `cn_user`, ошибка сети — `AUTH_CALL_REMOTE`, `queryGetCrmUrl` и `geturlfornsi` собирают `cv_url`, иное имя — `NOTFOUND_QUERY`. Проверка: `go test` в модуле с подставным SOAP и HTTP, без сети.

## 7. share

- [x] 7.1 Вычисление JS-выражения через QuickJS: `result = (тело)`, глобалы входа. Синтаксическая ошибка возвращается вызывающему. Проверка: `go test` в `share`.

## 8. plugins/redis_provider

- [x] 8.1 Модуль, `go.work`, Provider `redis`. Выражение QuickJS даёт `command`/`args`, неизвестная команда — ошибка, `resultPath` режет ответ. Проверка: `go test` в модуле с подставным клиентом, без сети.

## 9. plugins/proxy_transparent_provider

- [x] 9.1 Модуль, `go.work`, Provider `proxy_transparent`. POST уходит на `gateUrl`, `data` становится строками, `err_code` — ошибка, не-JSON пишется в ответ клиенту. Проверка: `go test` в модуле с подставным HTTP.

## 10. plugins/rest_essence_proxy_provider

- [x] 10.1 Модуль, `go.work`, Provider `rest_essence_proxy`. URL из `defaultGateUrl` и тела query, пустое тело — 101, 403 — `REQUIRED_AUTH`, JSON — строки. Проверка: `go test` в модуле с подставным HTTP.

## 11. plugins/rest_transform_proxy_provider

- [x] 11.1 Модуль, `go.work`, Provider `rest_transform_proxy`. Выражение QuickJS задаёт URL и метод, пустое тело — 101, `resultPath` режет ответ, `proxyResult` отдаёт тело клиенту. Проверка: `go test` в модуле с подставным HTTP.

## 12. plugins/grpc_transform_proxy_provider

- [x] 12.1 Модуль, `go.work`, Provider `grpc_transform_proxy`. Proto грузится при старте, выражение QuickJS задаёт метод, нет метода — 101, `cacheClient` переиспользует клиент. Проверка: `go test` в модуле с подставным вызовом, без внешнего сервиса.
