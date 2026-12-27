# Документация плагинов

Русский | [English](../en/README.md)

Каждый плагин описан в отдельном файле каталога [`plugins/`](plugins/). Имя файла совпадает с именем плагина в YAML (`var Plugin`), не с папкой модуля.

Источники Postgres и Oracle: [`datasource.md`](datasource.md). Плагины ссылаются на имя из списка `dataSource`.

## Общие поля записи

Параметры класса лежат в `parameter`. Ключи без префиксов `cv`/`cn`/`cl`.

Строковое поле записи или параметра может содержать макрос конфига синтаксиса [`text/template`](https://pkg.go.dev/text/template): `"{{ .server.port }}"`. Данные шаблона — дерево конфига, поэтому поле читается с точкой. Подстановка выполняется при чтении значения. Макрос можно вставить в середину строки. Нет ключа — остаётся исходная строка. После загрузки переменных окружения доступен `global.env`: `"{{ .global.env.HOME }}"`.

| Поле | Где | Назначение |
| --- | --- | --- |
| `name` | все | Имя экземпляра в конфиге |
| `plugin` | все | Имя класса плагина |
| `disable` | все | Не поднимать запись |
| `parameter` | все | Параметры класса |
| `path` | context | HTTP-маршрут |
| `sessionStore` | context | Хранилище сессий |
| `skipAccessLog` | context | Не писать access log |
| `enableHelmet`, `helmet` | context | Заголовки Helmet |
| `enableCors`, `cors` | context | Заголовки CORS |
| `maxPostSize`, `maxFileSize`, `maxLogParamLen` | context | Лимиты тела, файла и access log |
| `lvlLogger` | context | Уровень лога запросов |
| `context` | provider, data | Контекст экземпляра; `all` — все |
| `provider` | data | Провайдер экземпляра; `all` — все |
| `require`, `default`, `order` | data | Обязательность, плагин по умолчанию, порядок цепочки |
| `enable`, `cron` | scheduler | Запуск по расписанию; `cron` с необязательными секундами |
| `shedlock` | scheduler | Блокировка задания в БД |

## shedlock

Секция пишется на записи `plugin.scheduler`, не внутри `parameter`. Нет секции — задание идёт без блокировки.

| Ключ | Обязательный | Описание |
| --- | --- | --- |
| `db.dataSource` | да | Имя источника Postgres |
| `table` | да | Таблица блокировок |
| `idField` | да | Колонка идентификатора, должна быть UNIQUE |
| `hostField` | да | Колонка хоста |
| `dateField` | да | Колонка времени захвата |
| `lockInterval` | нет | Срок жизни чужой блокировки, длительность Go. Пусто — `5m` |

Идентификатор блокировки — `name` записи, держатель — hostname. Свободная строка или дата старше `lockInterval` даёт выполнение; после него строка этого `name` и хоста удаляется. Неполный конфиг, кривой идентификатор или источник не Postgres — ошибка в логе, задача не ставится.

`ParamsInfo` любого scheduler-класса дополняется этим описанием `shedlock`.

```yaml
plugin:
  scheduler:
  - name: reload_meta
    plugin: reload_provider
    enable: true
    cron: "0 */10 * * * *"
    shedlock:
      db:
        dataSource: core
      table: s_mt.t_lock
      idField: ck_id
      hostField: cv_host
      dateField: ct_lock
      lockInterval: 5m
    parameter:
      providerName: meta
      contextName: essence
```

## sessionStore и skipAccessLog

Поля пишутся на записи `plugin.context`, не внутри `parameter`. `skipAccessLog: true` отключает access log маршрута. Нет `sessionStore` — cookie `essence.sid` и сессии в памяти.

| Ключ | Описание |
| --- | --- |
| `sessionStore.plugin` | `database` — сессии в Postgres, иначе память |
| `sessionStore.db.dataSource` | Источник для `plugin: database` |
| `sessionStore.secret` | Секрет cookie |
| `sessionStore.cookie` | `name`, `path`, `domain`, `maxAge`, `secure`, `httpOnly`, `sameSite`, `partitioned` |
| `skipAccessLog` | Не писать access log |

`ParamsInfo` любого context-класса дополняется описанием `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize` и `lvlLogger`.

## CORS

`enableCors` и `cors` пишутся на записи `plugin.context`, не внутри `parameter`. `enableCors` по умолчанию `true`. Тогда маршрут ставит заголовки CORS, как `cors(params.cors)` в Node. Preflight `OPTIONS` завершается ответом `optionsSuccessStatus`, если `preflightContinue` не включён.

| Ключ | По умолчанию | Описание |
| --- | --- | --- |
| `cors.origin` | `*` | `Access-Control-Allow-Origin`. `true` отражает Origin запроса, `false` отключает CORS |
| `cors.methods` | `GET,PUT,POST,DELETE` | `Access-Control-Allow-Methods` |
| `cors.allowedHeaders` | | `Access-Control-Allow-Headers`. Пусто — отражаются заголовки preflight |
| `cors.exposedHeaders` | | `Access-Control-Expose-Headers` |
| `cors.credentials` | false | `Access-Control-Allow-Credentials` |
| `cors.maxAge` | | `Access-Control-Max-Age` |
| `cors.preflightContinue` | false | Передать preflight дальше обработчику |
| `cors.optionsSuccessStatus` | 200 | Статус успешного `OPTIONS` |

## Helmet

`enableHelmet` и `helmet` пишутся на записи `plugin.context`, не внутри `parameter`. `enableHelmet` по умолчанию `true`. Тогда на ответы маршрута ставятся заголовки Helmet 8. `helmet` — вложенный конфиг. Пустой объект оставляет значения Helmet по умолчанию. Старая JSON-строка тоже читается. `enableHelmet: false` заголовки не ставит. У блока с `enable: false` заголовок не ставится.

| Ключ | По умолчанию | Описание |
| --- | --- | --- |
| `contentSecurityPolicy.enable` | true | Заголовок `Content-Security-Policy` |
| `contentSecurityPolicy.reportOnly` | false | Писать `Content-Security-Policy-Report-Only` |
| `contentSecurityPolicy.useDefaults` | true | Добавить директивы Helmet по умолчанию |
| `contentSecurityPolicy.directives` | | Источники директив через пробел: `defaultSrc`, `baseUri`, `childSrc`, `connectSrc`, `fontSrc`, `formAction`, `frameAncestors`, `frameSrc`, `imgSrc`, `manifestSrc`, `mediaSrc`, `objectSrc`, `scriptSrc`, `scriptSrcAttr`, `scriptSrcElem`, `styleSrc`, `styleSrcAttr`, `styleSrcElem`, `workerSrc`, `sandbox`, `reportTo`, `upgradeInsecureRequests` |
| `crossOriginEmbedderPolicy.enable` | false | Заголовок `Cross-Origin-Embedder-Policy` |
| `crossOriginEmbedderPolicy.policy` | `require-corp` | `require-corp`, `credentialless`, `unsafe-none` |
| `crossOriginOpenerPolicy.enable` | true | Заголовок `Cross-Origin-Opener-Policy` |
| `crossOriginOpenerPolicy.policy` | `same-origin` | `same-origin`, `same-origin-allow-popups`, `noopener-allow-popups`, `unsafe-none` |
| `crossOriginResourcePolicy.enable` | true | Заголовок `Cross-Origin-Resource-Policy` |
| `crossOriginResourcePolicy.policy` | `same-origin` | `same-origin`, `same-site`, `cross-origin` |
| `originAgentCluster` | true | Заголовок `Origin-Agent-Cluster: ?1` |
| `referrerPolicy.enable` | true | Заголовок `Referrer-Policy` |
| `referrerPolicy.policy` | `no-referrer` | Политика referrer |
| `strictTransportSecurity.enable` | true | Заголовок `Strict-Transport-Security` |
| `strictTransportSecurity.maxAge` | 31536000 | `max-age` в секундах |
| `strictTransportSecurity.includeSubDomains` | true | `includeSubDomains` |
| `strictTransportSecurity.preload` | false | `preload` |
| `xContentTypeOptions` | true | `X-Content-Type-Options: nosniff` |
| `xDnsPrefetchControl.enable` | true | Заголовок `X-DNS-Prefetch-Control` |
| `xDnsPrefetchControl.allow` | false | `on`, иначе `off` |
| `xDownloadOptions` | true | `X-Download-Options: noopen` |
| `xFrameOptions.enable` | true | Заголовок `X-Frame-Options` |
| `xFrameOptions.action` | `sameorigin` | `deny` или `sameorigin` |
| `xPermittedCrossDomainPolicies.enable` | true | Заголовок `X-Permitted-Cross-Domain-Policies` |
| `xPermittedCrossDomainPolicies.permittedPolicies` | `none` | `none`, `master-only`, `by-content-type`, `all` |
| `xPoweredBy` | true | Убрать `X-Powered-By` |
| `xXssProtection` | true | `X-XSS-Protection: 0` |

## Лимиты и лог context

Ключи пишутся на записи `plugin.context`, не внутри `parameter`. Нет значения — берётся значение по умолчанию. Старый ключ в `parameter` ещё читается.

| Ключ | По умолчанию | Описание |
| --- | --- | --- |
| `maxPostSize` | 10485760 | Максимальный размер тела запроса в байтах |
| `maxFileSize` | 10485760 | Максимальный размер одного загружаемого файла в байтах |
| `maxLogParamLen` | 2048 | Длина параметров в access log на уровне trace |
| `lvlLogger` | | Уровень лога запросов этого context. `NOTSET` и пусто — уровень `server.loggerLevel` |

У провайдера `parameter.lvlLogger` задаёт уровень лога запросов этого провайдера.

## Список

| Имя | Тип | Файл |
| --- | --- | --- |
| `essence` | Context | [essence.md](plugins/essence.md) |
| `probe` | Context | [probe.md](plugins/probe.md) |
| `mock` | Context | [mock.md](plugins/mock.md) |
| `integration_context` | Context | [integration_context.md](plugins/integration_context.md) |
| `database` | Provider | [database.md](plugins/database.md) |
| `integration` | Provider | [integration.md](plugins/integration.md) |
| `admin_gate` | Provider | [admin_gate.md](plugins/admin_gate.md) |
| `redis` | Provider | [redis.md](plugins/redis.md) |
| `proxy_transparent` | Provider | [proxy_transparent.md](plugins/proxy_transparent.md) |
| `rest_essence_proxy` | Provider | [rest_essence_proxy.md](plugins/rest_essence_proxy.md) |
| `rest_transform_proxy` | Provider | [rest_transform_proxy.md](plugins/rest_transform_proxy.md) |
| `grpc_transform_proxy` | Provider | [grpc_transform_proxy.md](plugins/grpc_transform_proxy.md) |
| `mock_auth` | AuthProvider | [mock_auth.md](plugins/mock_auth.md) |
| `core_auth` | AuthProvider | [core_auth.md](plugins/core_auth.md) |
| `ad_auth` | AuthProvider | [ad_auth.md](plugins/ad_auth.md) |
| `pko_auth` | AuthProvider | [pko_auth.md](plugins/pko_auth.md) |
| `keycloak_auth` | AuthProvider | [keycloak_auth.md](plugins/keycloak_auth.md) |
| `crm_ws_auth` | AuthProvider | [crm_ws_auth.md](plugins/crm_ws_auth.md) |
| `prepare_query` | Data | [prepare_query.md](plugins/prepare_query.md) |
| `default_pagination` | Data | [default_pagination.md](plugins/default_pagination.md) |
| `json_row_column_extractor` | Data | [json_row_column_extractor.md](plugins/json_row_column_extractor.md) |
| `encoder` | Data | [encoder.md](plugins/encoder.md) |
| `grid_to_excel` | Data | [grid_to_excel.md](plugins/grid_to_excel.md) |
| `extractor_file_to_json` | Data | [extractor_file_to_json.md](plugins/extractor_file_to_json.md) |
| `assets_storage` | Data | [assets_storage.md](plugins/assets_storage.md) |
| `s3_storage` | Data | [s3_storage.md](plugins/s3_storage.md) |
| `module_storage` | Data | [module_storage.md](plugins/module_storage.md) |
| `patcher` | Data | [patcher.md](plugins/patcher.md) |
| `opa_render` | Data | [opa_render.md](plugins/opa_render.md) |
| `uspo_integration` | Data | [uspo_integration.md](plugins/uspo_integration.md) |
| `essence_report_integration` | Data | [essence_report_integration.md](plugins/essence_report_integration.md) |
| `core_localization` | Event | [core_localization.md](plugins/core_localization.md) |
| `core_notification` | Event | [core_notification.md](plugins/core_notification.md) |
| `core_semaphore` | Event | [core_semaphore.md](plugins/core_semaphore.md) |
| `check_essence_update` | Event | [check_essence_update.md](plugins/check_essence_update.md) |
| `reload_provider` | Scheduler | [reload_provider.md](plugins/reload_provider.md) |
