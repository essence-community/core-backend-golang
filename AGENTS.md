# AGENTS.md

Инструкции для агентов в этом репозитории. Правила в конце перенесены из `.cursor/rules`.

## Репозиторий

Go workspace `1.26.10` (`go.work`). HTTP-сервер `ungate` (gin) грузит плагины как `.so` из каталога `plugin/` рядом с исполняемым файлом.

| Путь | Модуль | Роль |
| --- | --- | --- |
| `share/` | `share` | Конфиг, сессии, ошибки, `share/db`, `share/plugin`, `share/script`, логгер |
| `ungate/` | `ungate` | Точка входа, HTTP, загрузка плагинов, кластер, уведомления |
| `plugins/*` | свой `go.mod` | 36 плагинов: Context, Provider, AuthProvider, Data, Event, Scheduler |
| `scripts/` | — | Перевод конфигов Node.js в `application.yaml`, упаковка JS-библиотек |
| `assets/js/` | — | `package.json` библиотек парсера: `lodash`, `moment`, `qs`, `js-yaml`, `uuid` |
| `example/application.yaml` | — | Пример конфига для `make run` |

Сборка: `make build` или `make compile` → `bin/ungate` и `bin/plugin/<папка>.so`. Нужны CGO и один тулчейн для плагина и `ungate`. `make pack-js` (`scripts/pack_js.sh`) ставит последние версии библиотек из `assets/js` и пишет `share/script/js/libs.js` для embed. `make install`, `make build` и `make test` вызывают `pack-js`, поэтому нужны Node.js и npm. Образ: `make docker-build` → `ungate:latest`, внутри `/usr/local/bin/ungate` и `/usr/local/bin/plugin`.

Конфиг: встроенный YAML, затем env `UNGATE_`, затем `UNGATE_CONFIG_PATH` и флаг `-c` / `-config`. Ключ уровня логов: `server.loggerLevel`. Старый конфиг Node.js переводят `scripts/node_config_to_application.py` и `scripts/node_config_to_application.js`.

Логгер: `share.InitLogger` вызывает `zap.ReplaceGlobals`. Дальше `zap.L()` или `context.Logger` (`*zap.Logger`). Уровень `trace` — `share.TraceLevel`, на шаг ниже `debug`. Не логировать через `fmt.Print*`, стандартный `log` или `slog`.

БД: `share/db` (`Connection`, `DataSource`). Postgres через pgx, Oracle через `github.com/sijms/go-ora/v2`. Запросы не ходят в БД в обход `share/db`.

JS-выражения query выполняет `share/script.Eval` на `github.com/go-quickjs/go-quickjs`: скрипт `result = (src)`. Перед выражением в глобалы кладутся `lodash`, `moment`, `QS`, `YAML`, `isEmpty`, `util`, `Buffer` и `UUID`. `JSON`, `Object`, `Array`, `Math`, `encodeURIComponent` и `decodeURIComponent` даёт сам движок. Функцию из карты globals выражение может вызвать. Это чистый Go, без CGO-библиотеки QuickJS.

Плагин экспортирует `var Plugin` типа `plugin.PluginInit`. Типы: `ProviderPlugin`, `AuthProviderPlugin`, `ContextPlugin`, `DataPlugin`, `EventPlugin`, `SchedulerPlugin`. Заготовки: `plugin.NewNullInitProviderPlugin`, `NewNullInitAuthProviderPlugin`, `NewNullInitContextPlugin`, `NewNullInitDataPlugin`, `NewNullInitEventPlugin`, `NewNullInitSchedulerPlugin`. Новый плагин — новый модуль в `plugins/`, `replace share => ../../share`, строка в `go.work`. Папка модуля оканчивается на суффикс типа, если его ещё нет: `_provider`, `_context`, `_event`, `_data`, `_scheduler`. У AuthProvider суффикс `_provider` или `_auth_provider`. Имя в YAML и в `var Plugin` суффикс папки не меняет. После создания плагина в `Dockerfile` добавить копирование его `go.mod` и `go.sum`:

```
COPY plugins/uspo_integration_data/go.mod plugins/uspo_integration_data/go.sum ./plugins/uspo_integration_data/
```

Плагин, который читает свои ключи конфига, задаёт описание параметров `ParamsInfo` в `params.go` через `SetParamsInfo`. В описание входят только эти ключи, без префикса типа. Класс без своих ключей своё описание не задаёт.

Документация плагинов: `docs/ru/plugins/<имя>.md` и `docs/en/plugins/<имя>.md`, имя — как в YAML и в `var Plugin`. Индексы: `docs/ru/README.md` и `docs/en/README.md`. Источники БД: `docs/ru/datasource.md` и `docs/en/datasource.md`. При изменении плагина, его параметров, поведения или состава плагинов обновить оба языка. Новый плагин — новые файлы в `docs/ru/plugins/` и `docs/en/plugins/` и строки в обоих индексах. Удалённый плагин — убрать файлы и строки индексов. Если меняется корневой `dataSource`, обновить оба файла datasource.

У функции, структуры и типа сразу над объявлением пишется комментарий на русском: что это и зачем.

Ошибки наружу из плагина: `share.ProcessError` и коды из `share/error_gate`. Ошибку, которую возвращаешь наверх, здесь не логировать: обернуть и вернуть. Лог — там, где ошибка дальше не возвращается (HTTP, `main`, горутина без возврата).

Проверка: `go test` в затронутом модуле или `make test`. Тесты есть в `share`, `ungate` и в модулях плагинов.

## Граница правил ниже

Файлы `.cursor/rules` описывают ещё и другой каркас. В этом репозитории его нет:

- `zap-logger.mdc` ссылается на `internal/logger` и префикс env `CHAT_AI_`. Здесь логгер — `share.InitLogger`, ключ `server.loggerLevel`, префикс env `UNGATE_`. Второй логгер не добавлять.
- `gorm-naming.mdc` — каталог `internal/database/model` отсутствует.
- `db-column-prefixes.mdc` — TypeORM-entity в репозитории нет.
- `db-pkg-functions.mdc` — каталога `dbms/` нет.

Правила действуют, когда появляются файлы из их glob. Имена колонок в SQL общие для GORM- и TypeORM-правил; префиксы не смешивать: `ck_r_` / `ck_d_` из правила колонок не схлопывать в `ck_`, если пишешь SQL или TypeORM.

## Логирование

Источник: `.cursor/rules/zap-logger.mdc` (`alwaysApply`, `**/*.go`).

Единственный логгер — `go.uber.org/zap`. Инициализация: `share.InitLogger` в `main` (`zap.ReplaceGlobals`). Дальше `zap.L()` или `plugin.Context.Logger`. Не использовать `fmt.Print*` для логов, стандартный `log` и `slog`. Не заводить второй враппер. `trace` пишется как `logger.Log(share.TraceLevel, msg, fields...)`.

- Поля структурированные, не `fmt.Sprintf` в тексте сообщения.
- Если вызывающий уже логирует ошибку, здесь не логировать: `return fmt.Errorf("...: %w", err)`.
- Лог ошибки только в конце цепочки, где ошибка дальше не возвращается.

## Пакеты Postgres

Источник: `.cursor/rules/db-pkg-functions.mdc` (`dbms/**/*.sql`, `**/*.sql`).

В Postgres нет пакетов Oracle. Один пакет = одна схема + файл `dbms/s_mp/<schema>.sql`.

| Слой | Схема | Функция | Вход |
| --- | --- | --- | --- |
| JSON | `pkg_json_<name>` | `f_modify_<entity>` | `jsonb`, возвращает `varchar` с JSON (`ck_id`, `cv_error`). Аргументы: `pv_user`, `pk_session`, `pc_json jsonb` |
| DML | `pkg_<name>` | `p_modify_<entity>` | rowtype таблицы (`INOUT pot_*`), не JSON |

`<name>` совпадает (`patcher`, `meta`, `scenario`). `f_modify_*` вызывает `p_modify_*`. DML не класть в `pkg_json_*`. JSON не разбирать в `p_modify_*`.

## Префиксы колонок

Источник: `.cursor/rules/db-column-prefixes.mdc` (`**/entities/**/*.ts`, `**/*Model.ts`, `**/*.sql`).

В SQL и в `name` колонки префикс обязателен. Свойство entity — без префикса, camelCase.

| Префикс | Смысл | Свойство |
| --- | --- | --- |
| `ck_` | идентификатор | `id` |
| `ck_r_` | FK / связь | `page`, `provider` |
| `ck_d_` | идентификатор справочника | `plugin` |
| `cv_` | текст | `name`, `description` |
| `cn_` | число | `order`, `action` |
| `cl_` | флаг (в БД 0/1) | `isRequired` |
| `cd_` | дата | `birthDate` |
| `ct_` | дата и время | `create` |
| `cj_` | JSON | `params`, `data` |
| `cct_` | длинный текст JSON | `body` |
| `ca_` | текст JSON-массива | `items` |
| `cb_` | binary / blob | `file` |
| `cr_` | enum | `type`, `access` |
| `cc_` | CLOB / длинный текст | `query` |

Префикс не писать в имя свойства. Префикс не убирать из `name` колонки и из SQL.

## Имена GORM

Источник: `.cursor/rules/gorm-naming.mdc` (`internal/database/model/**/*.go`).

Всегда задавать `TableName()` и явные `column:` / имена индексов. На дефолты GORM (`users`, `id`, `created_at`) не полагаться.

Таблицы: префикс `t_`, единственное число, snake_case (`t_user`, `t_user_session`).

| Префикс | Смысл | Тип Go |
| --- | --- | --- |
| `ck_` | идентификаторы, FK, внешние id | `uuid.UUID`, `string`, `int64` |
| `cl_` | флаги | `bool` |
| `ct_` | дата и время | `time.Time`, `*time.Time` |
| `cb_` | binary | `[]byte` |
| `cv_` | текст | `string` |
| `cn_` | числа, не id | `int`, `int64`, `float64` |

Аудит в `BaseModel`: `ck_create`, `ct_create`, `ck_modify`, `ct_modify`, `ct_delete`. Id чата и пользователя — идентификаторы: `ck_chat_id`, не `cn_`.

Индексы и ограничения, префикс `cin_`:

| Префикс | Назначение |
| --- | --- |
| `cin_i_` | неуникальный индекс |
| `cin_u_` | уникальный индекс |
| `cin_r_` | связь (FK или уникальная пара с другой таблицей) |
| `cin_c_` | check |

Шаблон: `cin_<kind>_<таблица без t_>_N` (`cin_u_user_1`, `cin_i_user_session_1`). Уникальная колонка, не связь: `uniqueIndex:cin_u_user_1`, не `index:...,unique`.
