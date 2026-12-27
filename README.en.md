# Core Backend Go

[Русский](README.md) | English

HTTP gateway `ungate` written in Go. Plugins are built as `.so` files and loaded from a directory next to the binary. Configuration is YAML; database access goes through `share/db`.

## Features

- Six plugin types: Context, Provider, AuthProvider, Data, Event, Scheduler
- YAML config overlaid with env `UNGATE_`, `UNGATE_CONFIG_PATH`, and the `-c` flag
- Postgres and Oracle data sources
- Sessions, WebSocket notifications, cluster over gRPC
- JS query expressions via QuickJS (`share/script`): `lodash`, `moment`, `QS`, `YAML`, `isEmpty`, `util`, `Buffer`, `UUID`
- Logs via `go.uber.org/zap`; level `server.loggerLevel`: `trace`, `debug`, `info`, `warn`, `error`

## Layout

```
core-backend-go/
├── share/                 # config, sessions, errors, share/db, share/plugin, share/script, logger
├── ungate/                # entry point, HTTP, plugin loader, cluster
├── plugins/               # plugin modules, each with its own go.mod
├── example/application.yaml
├── assets/js/             # package.json for share/script libraries
├── scripts/               # node_config_to_application.py / .js and pack_js.sh
├── Dockerfile
├── Makefile
└── go.work
```

Plugins are loaded from `<executable directory>/plugin/*.so`. The file name is the module folder name. The plugin name in YAML and in `var Plugin` does not include the folder suffix.

Per-plugin notes: [`docs/en/README.md`](docs/en/README.md).

## Requirements

- Go 1.26.10 or newer
- Node.js and npm: `make pack-js` downloads the latest `lodash`, `moment`, `qs`, `js-yaml`, and `uuid` and embeds them in `share/script`
- A C compiler: plugins are built with `CGO_ENABLED=1` and `-buildmode=plugin`
- `ungate` and plugins must be built with the same toolchain
- Postgres and Oracle, depending on the configured data sources

## Build and run

```bash
make install
make build
make run
```

`make install`, `make build`, and `make test` call `make pack-js` first. `make build` writes `bin/ungate` and `bin/plugin/<folder>.so`. `make run` starts the binary with `example/application.yaml`. For another config:

```bash
bin/ungate -c /path/to/application.yaml
```

Flags: `-c` / `-config`, `-d` / `-debug`, `-v` / `-version`, `-h` / `-help`.

Config order: built-in YAML, env `UNGATE_`, files from `UNGATE_CONFIG_PATH`, then `-c`. Multiple files are separated by `,` or `;`.

The built-in config sets `server.port: 8080`. You do not need to repeat the port in `example/application.yaml`.

Tests:

```bash
make test
```

## Docker

```bash
make docker-build
docker run --rm -p 8080:8080 \
  -v "$PWD/example/application.yaml:/etc/ungate/application.yaml" \
  ungate
```

Image `ungate:latest`: binary `/usr/local/bin/ungate`, plugins `/usr/local/bin/plugin`, default config `/etc/ungate/application.yaml` (`UNGATE_CONFIG_PATH`). `make docker-run` builds the image and starts a container with `--env-file` from `.env` (or `.env.development` / `.env.test` / `.env.production` / `.env.local` when `FILE_ENV` is set). Data sources in the example point at `localhost` — a container needs a config with reachable DB addresses.

## Config

Working example: `example/application.yaml`. Plugin keys have no `cv`/`cn`/`cl` prefixes. Database sources are the `dataSource` list; see [`docs/en/datasource.md`](docs/en/datasource.md).

A string value may contain a macro in [`text/template`](https://pkg.go.dev/text/template) syntax: `"{{ .server.port }}"`. The template data is the config tree, so a field is read with a leading dot. Substitution happens when the value is read. A macro may sit inside a string: `"http://127.0.0.1:{{ .server.port }}"`. If the referenced key is itself a macro, substitution repeats. A missing key leaves the original string. After environment variables are loaded, `global.env` is available: `"{{ .global.env.HOME }}"`.

Legacy Node.js configs are converted by `scripts/node_config_to_application.py` and `scripts/node_config_to_application.js`. The argument is a directory of `t_context`, `t_providers`, `t_plugins`, `t_events`, `t_schedulers`, and `t_servers` files in YAML, TOML, or JSON. If `logger.json` is present, the level is read from `loggers.root.level`; otherwise it is `INFO`. Identical DB connections are merged into one datasource. `CoreAuthPG` and `CoreAuthOracle` become `core_auth`, `TokenBearerAuth` becomes `keycloak_auth` with `isTokenBearer`, `AuthCrmWs` becomes `crm_ws_auth`, and `PqAddedDefaultPaginationAndFilter` becomes `default_pagination`. `t_query` records are skipped. Without `-o`, the result is written to stdout.

```bash
python3 scripts/node_config_to_application.py /path/to/node-config -o application.yaml
node scripts/node_config_to_application.js /path/to/node-config -o application.yaml
```

Python: PyYAML, plus `tomli` for TOML. Node.js: `js-yaml`.

## Plugins

| Folder | Name | Type |
| --- | --- | --- |
| `essence_context` | `essence` | Context |
| `probe_context` | `probe` | Context |
| `mock_context` | `mock` | Context |
| `integration_context` | `integration_context` | Context |
| `database_provider` | `database` | Provider |
| `admin_gate_provider` | `admin_gate` | Provider |
| `redis_provider` | `redis` | Provider |
| `proxy_transparent_provider` | `proxy_transparent` | Provider |
| `rest_essence_proxy_provider` | `rest_essence_proxy` | Provider |
| `rest_transform_proxy_provider` | `rest_transform_proxy` | Provider |
| `grpc_transform_proxy_provider` | `grpc_transform_proxy` | Provider |
| `mock_auth_provider` | `mock_auth` | AuthProvider |
| `core_auth_provider` | `core_auth` | AuthProvider |
| `ad_auth_provider` | `ad_auth` | AuthProvider |
| `pko_auth_auth_provider` | `pko_auth` | AuthProvider |
| `keycloak_auth_auth_provider` | `keycloak_auth` | AuthProvider |
| `crm_ws_auth_provider` | `crm_ws_auth` | AuthProvider |
| `prepare_query_data` | `prepare_query` | Data |
| `default_pagination_data` | `default_pagination` | Data |
| `json_row_column_extractor_data` | `json_row_column_extractor` | Data |
| `encoder_data` | `encoder` | Data |
| `grid_to_excel_data` | `grid_to_excel` | Data |
| `extractor_file_to_json_data` | `extractor_file_to_json` | Data |
| `assets_storage_data` | `assets_storage` | Data |
| `s3_storage_data` | `s3_storage` | Data |
| `module_storage_data` | `module_storage` | Data |
| `patcher_data` | `patcher` | Data |
| `opa_render_data` | `opa_render` | Data |
| `uspo_integration_data` | `uspo_integration` | Data |
| `essence_report_integration_data` | `essence_report_integration` | Data |
| `core_localization_event` | `core_localization` | Event |
| `core_notification_event` | `core_notification` | Event |
| `core_semaphore_event` | `core_semaphore` | Event |
| `check_essence_update_event` | `check_essence_update` | Event |
| `reload_provider_scheduler` | `reload_provider` | Scheduler |

A new plugin is a module in `plugins/`, `replace share => ../../share`, and a line in `go.work`. The folder ends with the type suffix if it does not already: `_provider`, `_context`, `_event`, `_data`, `_scheduler`. AuthProvider uses `_provider` or `_auth_provider`. After creating the module, add `go.mod` and `go.sum` copy lines to `Dockerfile`:

```
COPY plugins/uspo_integration_data/go.mod plugins/uspo_integration_data/go.sum ./plugins/uspo_integration_data/
```

Export:

```go
package main

import "share/plugin"

// Plugin регистрирует провайдер в загрузчике .so.
var Plugin = plugin.NewNullInitProviderPlugin("my_provider", NewProviderPlugin)
```

A class that reads its own config keys describes them in `params.go` via `SetParamsInfo`. Keys have no type prefix. Functions, structs, and types have a comment in Russian immediately above the declaration.

HTTP routes are set by `plugin.context[].path`. Notifications: WebSocket with subprotocol `notification` and query `session`.

## Logging

Only `go.uber.org/zap`. After `share.InitLogger` — `zap.L()` or `plugin.Context.Logger`. Structured fields. An error is logged at the end of the chain; otherwise it is wrapped and returned.
