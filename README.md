# Core Backend Go

Русский | [English](README.en.md)

HTTP-шлюз `ungate` на Go. Плагины собираются как `.so` и подключаются из каталога рядом с бинарником. Конфигурация — YAML, доступ к БД — через `share/db`.

## Возможности

- Плагины шести типов: Context, Provider, AuthProvider, Data, Event, Scheduler
- Конфиг YAML с наложением env `UNGATE_`, `UNGATE_CONFIG_PATH` и флага `-c`
- Источники Postgres и Oracle
- Сессии, уведомления по WebSocket, кластер по gRPC
- JS-выражения query через QuickJS (`share/script`): `lodash`, `moment`, `QS`, `YAML`, `isEmpty`, `util`, `Buffer`, `UUID`
- Логи `go.uber.org/zap`, уровень `server.loggerLevel`: `trace`, `debug`, `info`, `warn`, `error`

## Структура

```
core-backend-go/
├── share/                 # конфиг, сессии, ошибки, share/db, share/plugin, share/script, логгер
├── ungate/                # точка входа, HTTP, загрузка плагинов, кластер
├── plugins/               # модули плагинов, каждый со своим go.mod
├── example/application.yaml
├── assets/js/             # package.json библиотек для share/script
├── scripts/               # node_config_to_application.py / .js и pack_js.sh
├── Dockerfile
├── Makefile
└── go.work
```

Плагины грузятся из `<каталог исполняемого файла>/plugin/*.so`. Имя файла — имя папки модуля. Имя плагина в YAML и в `var Plugin` суффикс папки не содержит.

Описание каждого плагина: [`docs/ru/README.md`](docs/ru/README.md).

## Требования

- Go 1.26.10 или новее
- Node.js и npm: `make pack-js` скачивает последние `lodash`, `moment`, `qs`, `js-yaml` и `uuid` и кладёт их в embed `share/script`
- C-компилятор: плагины собираются с `CGO_ENABLED=1` и `-buildmode=plugin`
- `ungate` и плагины собираются одним тулчейном
- Postgres и Oracle — по конфигу источников

## Сборка и запуск

```bash
make install
make build
make run
```

`make install`, `make build` и `make test` сначала вызывают `make pack-js`. `make build` кладёт `bin/ungate` и `bin/plugin/<папка>.so`. `make run` запускает бинарник с `example/application.yaml`. Другой конфиг:

```bash
bin/ungate -c /path/to/application.yaml
```

Флаги: `-c` / `-config`, `-d` / `-debug`, `-v` / `-version`, `-h` / `-help`.

Порядок конфига: встроенный YAML, env `UNGATE_`, файлы из `UNGATE_CONFIG_PATH`, затем `-c`. Несколько файлов разделяются `,` или `;`.

Встроенный конфиг задаёт `server.port: 8080`. В `example/application.yaml` порт можно не повторять.

Проверка:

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

Образ `ungate:latest`: бинарник `/usr/local/bin/ungate`, плагины `/usr/local/bin/plugin`, конфиг по умолчанию `/etc/ungate/application.yaml` (`UNGATE_CONFIG_PATH`). `make docker-run` собирает образ и запускает контейнер с `--env-file` из `.env` (или `.env.development` / `.env.test` / `.env.production` / `.env.local` при `FILE_ENV`). Источники в примере смотрят на `localhost` — для контейнера нужен конфиг с доступными адресами БД.

## Конфиг

Рабочий пример: `example/application.yaml`. Ключи плагина без префиксов `cv`/`cn`/`cl`. Источники БД — список `dataSource`, описание: [`docs/ru/datasource.md`](docs/ru/datasource.md).

Строковое значение может содержать макрос синтаксиса [`text/template`](https://pkg.go.dev/text/template): `"{{ .server.port }}"`. Данные шаблона — дерево конфига, поэтому поле читается с точкой. Подстановка выполняется при чтении значения. Макрос можно вставить в середину строки: `"http://127.0.0.1:{{ .server.port }}"`. Если ключ сам является макросом, подстановка повторяется. Нет ключа — остаётся исходная строка. После загрузки переменных окружения доступен `global.env`: `"{{ .global.env.HOME }}"`.

Старые конфиги Node.js переводят `scripts/node_config_to_application.py` и `scripts/node_config_to_application.js`. Аргумент — каталог с файлами `t_context`, `t_providers`, `t_plugins`, `t_events`, `t_schedulers` и `t_servers` в YAML, TOML или JSON. Если есть `logger.json`, уровень берётся из `loggers.root.level`, иначе `INFO`. Одинаковые подключения БД сводятся в один datasource. `CoreAuthPG` и `CoreAuthOracle` становятся `core_auth`, `TokenBearerAuth` — `keycloak_auth` с `isTokenBearer`, `AuthCrmWs` — `crm_ws_auth`, `PqAddedDefaultPaginationAndFilter` — `default_pagination`. Записи `t_query` пропускаются. Без `-o` результат пишется в stdout.

```bash
python3 scripts/node_config_to_application.py /path/to/node-config -o application.yaml
node scripts/node_config_to_application.js /path/to/node-config -o application.yaml
```

Python: PyYAML, для TOML ещё `tomli`. Node.js: `js-yaml`.

## Плагины

| Папка | Имя | Тип |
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

Новый плагин — модуль в `plugins/`, `replace share => ../../share`, строка в `go.work`. Папка оканчивается на суффикс типа, если его ещё нет: `_provider`, `_context`, `_event`, `_data`, `_scheduler`. У AuthProvider суффикс `_provider` или `_auth_provider`. После создания модуля в `Dockerfile` добавить копирование `go.mod` и `go.sum`:

```
COPY plugins/uspo_integration_data/go.mod plugins/uspo_integration_data/go.sum ./plugins/uspo_integration_data/
```

Экспорт:

```go
package main

import "share/plugin"

// Plugin регистрирует провайдер в загрузчике .so.
var Plugin = plugin.NewNullInitProviderPlugin("my_provider", NewProviderPlugin)
```

Класс, который читает свои ключи конфига, описывает их в `params.go` через `SetParamsInfo`. Ключи без префикса типа. У функции, структуры и типа сразу над объявлением — комментарий на русском.

Маршруты HTTP задаёт `plugin.context[].path`. Уведомления: WebSocket с подпротоколом `notification` и query `session`.

## Логирование

Только `go.uber.org/zap`. После `share.InitLogger` — `zap.L()` или `plugin.Context.Logger`. Поля структурированные. Ошибку логирует конец цепочки, иначе её оборачивают и возвращают.
