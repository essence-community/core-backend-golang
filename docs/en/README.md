# Plugin documentation

[Русский](../ru/README.md) | English

Each plugin is described in its own file under [`plugins/`](plugins/). The file name matches the plugin name in YAML (`var Plugin`), not the module folder.

Postgres and Oracle sources: [`datasource.md`](datasource.md). Plugins refer to a name from the `dataSource` list.

## Common record fields

Class parameters live in `parameter`. Keys have no `cv`/`cn`/`cl` prefixes.

A string field of a record or parameter may contain a config macro in [`text/template`](https://pkg.go.dev/text/template) syntax: `"{{ .server.port }}"`. The template data is the config tree, so a field is read with a leading dot. Substitution happens when the value is read. A macro may sit inside a string. A missing key leaves the original string. After environment variables are loaded, `global.env` is available: `"{{ .global.env.HOME }}"`.

| Field | Used by | Purpose |
| --- | --- | --- |
| `name` | all | Instance name in config |
| `plugin` | all | Plugin class name |
| `disable` | all | Skip the record |
| `parameter` | all | Class parameters |
| `path` | context | HTTP route |
| `sessionStore` | context | Session store |
| `skipAccessLog` | context | Skip access log |
| `enableHelmet`, `helmet` | context | Helmet headers |
| `enableCors`, `cors` | context | CORS headers |
| `maxPostSize`, `maxFileSize`, `maxLogParamLen` | context | Body, file, and access-log limits |
| `lvlLogger` | context | Request log level |
| `context` | provider, data | Instance context; `all` means every context |
| `provider` | data | Instance provider; `all` means every provider |
| `require`, `default`, `order` | data | Required flag, default plugin, chain order |
| `enable`, `cron` | scheduler | Run on a schedule; seconds in `cron` are optional |
| `shedlock` | scheduler | Job lock in the database |

## shedlock

The section belongs on the `plugin.scheduler` record, not inside `parameter`. Without it the job runs with no lock.

| Key | Required | Description |
| --- | --- | --- |
| `db.dataSource` | yes | Postgres source name |
| `table` | yes | Lock table |
| `idField` | yes | Identifier column, must be UNIQUE |
| `hostField` | yes | Host column |
| `dateField` | yes | Acquire timestamp column |
| `lockInterval` | no | Lifetime of another host's lock, Go duration. Empty means `5m` |

The lock id is the record `name`; the holder is the hostname. A free row, or a date older than `lockInterval`, allows the run; afterwards the row for this `name` and host is deleted. An incomplete config, a bad identifier, or a non-Postgres source is logged and the job is not scheduled.

`ParamsInfo` of every scheduler class is extended with this `shedlock` description.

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

## sessionStore and skipAccessLog

The fields belong on the `plugin.context` record, not inside `parameter`. `skipAccessLog: true` disables the route access log. Without `sessionStore` the cookie is `essence.sid` and sessions stay in memory.

| Key | Description |
| --- | --- |
| `sessionStore.plugin` | `database` stores sessions in Postgres; otherwise memory |
| `sessionStore.db.dataSource` | Source for `plugin: database` |
| `sessionStore.secret` | Cookie secret |
| `sessionStore.cookie` | `name`, `path`, `domain`, `maxAge`, `secure`, `httpOnly`, `sameSite`, `partitioned` |
| `skipAccessLog` | Skip access log |

`ParamsInfo` of every context class is extended with the `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize`, and `lvlLogger` description.

## CORS

`enableCors` and `cors` belong on the `plugin.context` record, not inside `parameter`. `enableCors` defaults to `true`. The route then sets CORS headers, the same as `cors(params.cors)` in Node. An `OPTIONS` preflight ends with `optionsSuccessStatus` unless `preflightContinue` is set.

| Key | Default | Description |
| --- | --- | --- |
| `cors.origin` | `*` | `Access-Control-Allow-Origin`. `true` reflects the request Origin, `false` disables CORS |
| `cors.methods` | `GET,PUT,POST,DELETE` | `Access-Control-Allow-Methods` |
| `cors.allowedHeaders` | | `Access-Control-Allow-Headers`. Empty reflects the preflight headers |
| `cors.exposedHeaders` | | `Access-Control-Expose-Headers` |
| `cors.credentials` | false | `Access-Control-Allow-Credentials` |
| `cors.maxAge` | | `Access-Control-Max-Age` |
| `cors.preflightContinue` | false | Pass the preflight to the handler |
| `cors.optionsSuccessStatus` | 200 | Status of a successful `OPTIONS` |

## Helmet

`enableHelmet` and `helmet` belong on the `plugin.context` record, not inside `parameter`. `enableHelmet` defaults to `true`. The route then sets Helmet 8 headers. `helmet` is a nested config. An empty object keeps the Helmet defaults. The old JSON string is still read. `enableHelmet: false` sets no headers. A block with `enable: false` omits that header.

| Key | Default | Description |
| --- | --- | --- |
| `contentSecurityPolicy.enable` | true | `Content-Security-Policy` header |
| `contentSecurityPolicy.reportOnly` | false | Write `Content-Security-Policy-Report-Only` |
| `contentSecurityPolicy.useDefaults` | true | Add the default Helmet directives |
| `contentSecurityPolicy.directives` | | Space-separated sources: `defaultSrc`, `baseUri`, `childSrc`, `connectSrc`, `fontSrc`, `formAction`, `frameAncestors`, `frameSrc`, `imgSrc`, `manifestSrc`, `mediaSrc`, `objectSrc`, `scriptSrc`, `scriptSrcAttr`, `scriptSrcElem`, `styleSrc`, `styleSrcAttr`, `styleSrcElem`, `workerSrc`, `sandbox`, `reportTo`, `upgradeInsecureRequests` |
| `crossOriginEmbedderPolicy.enable` | false | `Cross-Origin-Embedder-Policy` header |
| `crossOriginEmbedderPolicy.policy` | `require-corp` | `require-corp`, `credentialless`, `unsafe-none` |
| `crossOriginOpenerPolicy.enable` | true | `Cross-Origin-Opener-Policy` header |
| `crossOriginOpenerPolicy.policy` | `same-origin` | `same-origin`, `same-origin-allow-popups`, `noopener-allow-popups`, `unsafe-none` |
| `crossOriginResourcePolicy.enable` | true | `Cross-Origin-Resource-Policy` header |
| `crossOriginResourcePolicy.policy` | `same-origin` | `same-origin`, `same-site`, `cross-origin` |
| `originAgentCluster` | true | `Origin-Agent-Cluster: ?1` header |
| `referrerPolicy.enable` | true | `Referrer-Policy` header |
| `referrerPolicy.policy` | `no-referrer` | Referrer policy |
| `strictTransportSecurity.enable` | true | `Strict-Transport-Security` header |
| `strictTransportSecurity.maxAge` | 31536000 | `max-age` in seconds |
| `strictTransportSecurity.includeSubDomains` | true | `includeSubDomains` |
| `strictTransportSecurity.preload` | false | `preload` |
| `xContentTypeOptions` | true | `X-Content-Type-Options: nosniff` |
| `xDnsPrefetchControl.enable` | true | `X-DNS-Prefetch-Control` header |
| `xDnsPrefetchControl.allow` | false | `on`, otherwise `off` |
| `xDownloadOptions` | true | `X-Download-Options: noopen` |
| `xFrameOptions.enable` | true | `X-Frame-Options` header |
| `xFrameOptions.action` | `sameorigin` | `deny` or `sameorigin` |
| `xPermittedCrossDomainPolicies.enable` | true | `X-Permitted-Cross-Domain-Policies` header |
| `xPermittedCrossDomainPolicies.permittedPolicies` | `none` | `none`, `master-only`, `by-content-type`, `all` |
| `xPoweredBy` | true | Remove `X-Powered-By` |
| `xXssProtection` | true | `X-XSS-Protection: 0` |

## Context limits and log

The keys belong on the `plugin.context` record, not inside `parameter`. A missing value uses the default. The old key inside `parameter` is still read.

| Key | Default | Description |
| --- | --- | --- |
| `maxPostSize` | 10485760 | Maximum request body size in bytes |
| `maxFileSize` | 10485760 | Maximum size of one uploaded file in bytes |
| `maxLogParamLen` | 2048 | Parameter length in the trace access log |
| `lvlLogger` | | Log level for requests of this context. `NOTSET` and empty keep `server.loggerLevel` |

Provider `parameter.lvlLogger` sets the log level for requests of that provider.

## List

| Name | Type | File |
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
