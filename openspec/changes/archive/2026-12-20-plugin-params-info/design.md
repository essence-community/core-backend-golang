# Design

## Context

См. proposal.md. `PluginInit.ParamsInfo` уже есть. `NullInitPlugin` без своего описания возвращает `BaseParams`. Конструкторы `NewNullInit*` отдают интерфейс `PluginInit`, а `SetParamsInfo` есть только у `*NullInitPlugin`. Форма `admin_gate` берёт описание класса и сама добавляет базовые поля типа, если их ещё нет. В YAML источник БД лежит как `parameter.db.dataSource`. Часть плагинов сейчас читает ключи с префиксом типа.

## Goals / Non-Goals

**Goals:**

- Каждый загруженный класс отдаёт описание ключей своего `parameter`.
- Ключи конфига плагина и их описание без префиксов типа.
- Описание остаётся в модуле плагина и использует типы `share/plugin`.

**Non-Goals:**

- Общая таблица схем вне плагинов.
- Запуск `InitParams` внутри плагина.
- Совместимость со старыми ключами, у которых остался префикс.

## Decisions

1. Плагин задаёт описание у своего `var Plugin`. Конструктор возвращает `PluginInit`, поэтому в `init()` пакета значение приводится к `*plugin.NullInitPlugin` и вызывается `SetParamsInfo`. Менять сигнатуры `NewNullInit*` не нужно. Альтернатива — хранить описание в каждом типе плагина и расширять интерфейс; это шире текущего API.
2. В описание входят только ключи конфига этого класса. Подпись берётся из Node `getParamsInfo`, если тот же смысл там есть. Иначе имя поля совпадает с ключом. Тип следует способу чтения: строка, `boolean`, `integer`, пароль для пароля и секрета, `long_string` для JSON-текста и списка строк, `form_nested` для объекта, `form_repeater` для списка объектов. Обязательным поле становится только если текущий код без него возвращает ошибку. Значение по умолчанию ставится только если код уже подставляет его сам.
3. Префикс типа с ключа конфига снимается: `cvS3Url` становится `s3Url`, `fvPath` — `path`, `flBefore` — `before`, `cnRowSize` — `rowSize`, `cl_audit` — `audit`, `cn_system` — `system`. У `mock_auth.users` поля становятся `id`, `login`, `password`, `actions`. Плагин читает новое имя. Старое имя не читается. Поля запроса, колонки SQL и исходящие поля CRM `cl_audit` и `cn_system` префикс сохраняют: это не ключи конфига плагина.
4. `db.dataSource` описывается как `form_nested` `db` с дочерним `dataSource`. Плоский ключ `db.dataSource` форма не сопоставит с деревом YAML. Поля подключения Node (`connectString` и пул) не добавляются: Go их не читает, источник берётся из общего `dataSource`.
5. Список строк (`readinessDataSource`, `livenessDataSource`, `startupDataSource`) описывается как `long_string`. `GetStringArray` уже принимает и YAML-список, и строку. `form_repeater` сменил бы форму значения.
6. Класс без своих ключей `SetParamsInfo` не вызывает. Пустая карта перебила бы базовое описание, потому что `ParamsInfo` отличает `nil` от пустой карты. Это касается `admin_gate`, `mock`, `prepare_query`, `grid_to_excel` и `pq_default_pagination`.
7. Базовые поля типа в описание класса не копируются. `ClassParams` отдаёт то, что вернул класс. Форма админки добавляет базу сама. Маска пароля смотрит описание класса, поэтому парольные ключи класса в описании обязательны.
8. Каталог ключей:

| Класс | Ключи |
| --- | --- |
| `database` | `db.dataSource`, `timeout` |
| `redis` | `url`, `username`, `password`, `extra` |
| `proxy_transparent` | `gateUrl`, `timeout` |
| `rest_essence_proxy` | `defaultGateUrl`, `timeout`, `includeHeaderIn`, `includeHeaderOut`, `excludeHeaderOut`, `proxy`, `httpsAgent` |
| `rest_transform_proxy` | `defaultGateUrl`, `timeout`, `defaultIncludeHeader`, `extraParam`, `extraHeaderIn` |
| `grpc_transform_proxy` | `host`, `port`, `typeCredentials`, `privateKey`, `certChain`, `proto`, `cacheClient`, `timeout` |
| `admin_gate` | своих ключей нет |
| `mock_auth` | `users`: `id`, `login`, `password`, `actions` |
| `core_auth_pg` | `db.dataSource`, `sessionDuration`, `guestAccount` |
| `ad_auth` | `adUrl`, `adLogin`, `adPassword`, `adBaseDN`, `adMapGroups` (`group`, `action`), `adMapUserAttr` (`inKey`, `outKey`) |
| `pko_auth` | `db.dataSource`, `adUrl`, `adLogin`, `adPassword`, `adBaseDN`, `adDefaultAction`, `adMapGroups` |
| `keycloak_auth` | `realmUrl`, `clientId`, `secret`, `redirectUri`, `idKey`, `keyCloakParamName`, `isSaveToken`, `isEnableRecursiveAuth`, `grantManagerConfig.realmUrl`, `mapKeyCloakGrant` (`role`, `action`), `mapKeyCloakUserInfo` (`inKey`, `outKey`) |
| `token_bearer_auth` | `realmUrl`, `clientId`, `secret`, `redirectUrl`, `idKey`, `mapKeyCloakGrant` (`role`, `action`) |
| `auth_crm_ws` | `urlWSDL`, `nsiGateUrl`, `urlCrmTemplate`, `sessionDuration`, `audit`, `system`, `queryAuth`, `queryMetaUsers`, `queryUsersActions`, `queryUsersDepartments`, `queryGetCrmUrl`, `queryToken` |
| `essence` | `db.dataSource`, `enableCache` |
| `probe` | `readinessDataSource`, `livenessDataSource`, `startupDataSource` |
| `mock` | своих ключей нет |
| `integration_context` | `db.dataSource`, `disableCache` |
| `prepare_query`, `grid_to_excel`, `pq_default_pagination` | своих ключей нет |
| `patcher` | `s3Url`, `s3Bucket`, `s3KeyId`, `s3SecretKey` |
| `s3_storage` | `bucket`, `dirColumn`, `dir`, `s3Url`, `keyId`, `secretKey` |
| `assets_storage` | `typeStorage`, `dirPath`, `dirColumn`, `dirDefault`, `s3Bucket`, `s3Url`, `s3KeyId`, `s3SecretKey`, `finalOut`, `keyFilePath` |
| `module_storage` | `typeStorage`, `path`, `s3Bucket`, `s3Url`, `s3KeyId`, `s3SecretKey` |
| `encoder` | `typeEncode`, `typeEncodePath`, `path`, `before`, `final`, `finalPath` |
| `opa_render` | `path`, `before`, `final`, `politicPath`, `inputPath`, `dataPath`, `queryPath`, `resultPath`, `dataDefault`, `queryDefault` |
| `extractor_file_to_json` | `csvDelimiter`, `rowSize` |
| `json_row_column_extractor` | `columns`, `extractSingleColumn` |
| `uspo_integration` | `urlReceiver`, `prefixPath`, `queryNotification`, `callBackUrl`, `exportUrl`, `maxExcelRows` |
| `essence_report_integration` | `urlReceiver`, `prefixPath`, `callBackUrl`, `exportUrl`, `maxExcelRows` |
| `core_localization` | `db.dataSource` |
| `core_semaphore` | `db.dataSource` |
| `core_notification` | `db.dataSource`, `authProvider`, `timeoutTimer` |
| `check_essence_update` | `db.dataSource`, `timeoutTimer`, `enableListen` |
| `reload_provider` | `providerName`, `contextName` |

`pko_auth` читает `adMapGroups` строкой, не списком объектов. `keycloak_auth` из `grantManagerConfig` читает только `realmUrl`. `redirectUri` у Keycloak и `redirectUrl` у TokenBearer — разные ключи, каждый остаётся своим.

## Risks / Trade-offs

- [Старый YAML с префиксом] → плагин новое имя читает, старое нет. Конфиг нужно поправить вручную.
- [Форма сохранит `users` только с полями описания] → в описании оставить поля, которые плагин читает; лишние ключи текущей записи форма может не показать.
- [Список probe как текст] → текущий YAML-список плагин продолжит читать; правка через форму может записать строку, которую `GetStringArray` тоже принимает.
- [`ClassParams` без базовых полей] → форма админки базу добавляет. Другой потребитель, которому нужна база вместе с ключами класса, должен сложить их так же.
- [Приведение к `*NullInitPlugin`] → все текущие `var Plugin` создаются через `NewNullInit*`. Если конструктор сменят, `init()` не задаст описание.

## Migration Plan

Описание появляется после пересборки `.so`. YAML с прежними ключами `cvS3Url`, `fvPath`, `cl_audit` и полями `users` `cv_login` нужно переписать на имена без префикса. Откат — вернуть прежние `.so` и прежний YAML.

## Open Questions

Нет.
