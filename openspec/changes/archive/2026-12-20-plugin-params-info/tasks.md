# Tasks

## 1. Провайдеры

- [x] 1.1 В `plugins/database_provider` задать `db.dataSource` и `timeout`. Проверка: `go test` в модуле, описание содержит вложенный `db.dataSource` и не содержит строку подключения.
- [x] 1.2 В `plugins/redis_provider` задать `url`, `username`, `password` и `extra`, пароль типа `password`. Проверка: `go test` в модуле.
- [x] 1.3 В `plugins/proxy_transparent_provider` задать `gateUrl` и `timeout`. Проверка: `go test` в модуле.
- [x] 1.4 В `plugins/rest_essence_proxy_provider` задать ключи из каталога design. Проверка: `go test` в модуле.
- [x] 1.5 В `plugins/rest_transform_proxy_provider` задать ключи из каталога design. Проверка: `go test` в модуле.
- [x] 1.6 В `plugins/grpc_transform_proxy_provider` задать ключи из каталога design, `privateKey` типа `password`. Проверка: `go test` в модуле.
- [x] 1.7 В `plugins/admin_gate_provider` своё описание не задавать. Проверка: `go test` в модуле, `ParamsInfo` остаётся базовым описанием провайдера.

## 2. Аутентификация

- [x] 2.1 В `plugins/mock_auth_provider` читать и описывать `users` с полями `id`, `login`, `password`, `actions`. Проверка: `go test` в модуле.
- [x] 2.2 В `plugins/core_auth_pg_auth_provider` задать `db.dataSource`, `sessionDuration` и `guestAccount`. Проверка: `go test` в модуле.
- [x] 2.3 В `plugins/ad_auth_auth_provider` задать ключи LDAP и повторители `adMapGroups` и `adMapUserAttr`. Проверка: `go test` в модуле.
- [x] 2.4 В `plugins/pko_auth_auth_provider` задать ключи из каталога design, `adMapGroups` строкой. Проверка: `go test` в модуле.
- [x] 2.5 В `plugins/keycloak_auth_auth_provider` задать ключи из каталога design, из `grantManagerConfig` только `realmUrl`. Проверка: `go test` в модуле.
- [x] 2.6 В `plugins/token_bearer_auth_auth_provider` задать ключи из каталога design, включая `redirectUrl`. Проверка: `go test` в модуле.
- [x] 2.7 В `plugins/auth_crm_ws_auth_provider` читать и описывать `audit` и `system` вместо `cl_audit` и `cn_system`, плюс остальные ключи каталога. Проверка: `go test` в модуле.

## 3. Контексты

- [x] 3.1 В `plugins/essence_context` задать `db.dataSource` и `enableCache`. Проверка: `go test` в модуле.
- [x] 3.2 В `plugins/probe_context` задать три списка источников как `long_string`. Проверка: `go test` в модуле.
- [x] 3.3 В `plugins/mock_context` своё описание не задавать. Проверка: `go test` в модуле, `ParamsInfo` остаётся базовым описанием контекста.
- [x] 3.4 В `plugins/integration_context` задать `db.dataSource` и `disableCache`. Проверка: `go test` в модуле.

## 4. Данные

- [x] 4.1 В `plugins/prepare_query_data` своё описание не задавать. Проверка: `go test` в модуле, описание пустое.
- [x] 4.2 В `plugins/grid_to_excel_data` своё описание не задавать. Проверка: `go test` в модуле, описание пустое.
- [x] 4.3 В `plugins/pq_default_pagination_data` своё описание не задавать. Проверка: `go test` в модуле, описание пустое.
- [x] 4.4 В `plugins/patcher_data` читать и описывать `s3Url`, `s3Bucket`, `s3KeyId`, `s3SecretKey`. Проверка: `go test` в модуле.
- [x] 4.5 В `plugins/s3_storage_data` читать и описывать `bucket`, `dirColumn`, `dir`, `s3Url`, `keyId`, `secretKey`. Проверка: `go test` в модуле.
- [x] 4.6 В `plugins/assets_storage_data` задать ключи из каталога design. Проверка: `go test` в модуле.
- [x] 4.7 В `plugins/module_storage_data` читать и описывать `typeStorage`, `path`, `s3Bucket`, `s3Url`, `s3KeyId`, `s3SecretKey`. Проверка: `go test` в модуле.
- [x] 4.8 В `plugins/encoder_data` читать и описывать `typeEncode`, `typeEncodePath`, `path`, `before`, `final`, `finalPath`. Проверка: `go test` в модуле.
- [x] 4.9 В `plugins/opa_render_data` читать и описывать ключи каталога без префиксов `fv` и `fl`. Проверка: `go test` в модуле.
- [x] 4.10 В `plugins/extractor_file_to_json_data` читать и описывать `csvDelimiter` и `rowSize`. Проверка: `go test` в модуле.
- [x] 4.11 В `plugins/json_row_column_extractor_data` задать `columns` и `extractSingleColumn`. Проверка: `go test` в модуле.
- [x] 4.12 В `plugins/uspo_integration_data` задать ключи из каталога design. Проверка: `go test` в модуле.
- [x] 4.13 В `plugins/essence_report_integration_data` задать ключи из каталога design. Проверка: `go test` в модуле.

## 5. События и планировщик

- [x] 5.1 В `plugins/core_localization_event` задать `db.dataSource`. Проверка: `go test` в модуле.
- [x] 5.2 В `plugins/core_semaphore_event` задать `db.dataSource`. Проверка: `go test` в модуле.
- [x] 5.3 В `plugins/core_notification_event` задать `db.dataSource`, `authProvider` и `timeoutTimer`. Проверка: `go test` в модуле.
- [x] 5.4 В `plugins/check_essence_update_event` задать `db.dataSource`, `timeoutTimer` и `enableListen`. Проверка: `go test` в модуле.
- [x] 5.5 В `plugins/reload_provider_scheduler` задать `providerName` и `contextName`. Проверка: `go test` в модуле.
