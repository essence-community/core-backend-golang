# Design

## Context

См. proposal.md. `ungate` уже вызывает `BeforeQueryExecutePerform` и `AfterQueryExecutePerform` по `plugin.data`. Ненулевой результат до провайдера подменяет выполнение. БД только через `share/db` и соединение запроса. Образец модуля — `plugins/pq_default_pagination_data`.

## Goals / Non-Goals

**Goals:**

- Десять Data-плагинов с теми же крючками и именами YAML, что в fork.

**Non-Goals:**

- Менять загрузчик, типы плагинов и `share/db`.
- Переносить `dbms*` и admin Node.

## Decisions

1. Каждый плагин — отдельный модуль `plugins/<dir>`, `NewNullInitDataPlugin`, строка в `go.work`. Имя в `var Plugin` совпадает с полем `plugin` YAML из proposal. Один общий модуль на все десять отвергнут: в YAML это разные записи.
2. До провайдера — `BeforeQueryExecutePerform`. После — `AfterQueryExecutePerform`. `Break` и пустой результат не читают канал, как у `json_row_column_extractor`.
3. `patcher` на `file` и `getfile` собирает zip и регистрирует его текстом текущего запроса через `context.Query.GetConnection()`. Свой пул не заводить. Строки `meta`, `user`, `integr`, `report` читаются тем же соединением и пишутся в changelog. В zip также gradle-обвязка.
4. Зависимости только в модуле плагина. `encoder`: `yaml.v3`, `encoding/xml`, `encoding/base64`. `grid_to_excel` и xlsx в `extractor_file_to_json`: `excelize`. CSV — `encoding/csv`. S3 (`s3_storage`, `assets_storage`, `module_storage`, `patcher`): клиент MinIO в модуле, path-style, как в fork. `opa_render`: `os/exec` бинаря `fvPath`, без библиотеки OPA. Лог — `context.Logger`.
5. Секреты (`cvSecretKey`, `s3SecretKey`) читаются из `parameter` YAML и в логи не пишутся.
6. Файлы upload плагины читают из `context.Params["files"]` (`name`, `body`, при необходимости `field` и `mime`). HTTP-слой multipart в `ungate` не меняется.
7. `opa_render` зовёт `fvPath eval -i input.json -d policy --stdin`. До провайдера без `flFinal` пишет `jt_rego_result`. Иначе подменяет результат разбором `result.*.bindings`.

## Risks / Trade-offs

- [Порядок в `plugin.data` легко перепутать с `prepare_query`] → в задаче на проверку, не в рантайме.
- [Бинарник OPA и корзина S3 снаружи процесса] → ошибка крючка, если их нет; плагин не стартует свой демон.
- [Патч meta читает десятки таблиц] → те же SQL, что в Node, через соединение запроса. Пустой список не создаёт sql-файл сущности.

## Migration Plan

Плагины не в YAML — поведение шлюза прежнее. Откат — убрать записи `plugin.data`.

## Open Questions

Нет.
