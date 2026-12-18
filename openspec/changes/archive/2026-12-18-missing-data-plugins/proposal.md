# Proposal

## Why

В `core-backend-fork` цепочка `plugin.data` умеет кодировать результат, выгружать Excel, разбирать файлы и ходить в хранилище и внешние отчёты. В этом репозитории этих data-плагинов нет: запрос доходит до провайдера без них.

## What Changes

- Десять модулей в `plugins/`, запись в `go.work`, экспорт `var Plugin` типа Data. Имена в YAML: `encoder`, `grid_to_excel`, `extractor_file_to_json`, `s3_storage`, `assets_storage`, `module_storage`, `patcher`, `opa_render`, `uspo_integration`, `essence_report_integration`.
- Поведение крючков как у Node: до провайдера или после, те же действия `upload`, `dml`, `file`, `getfile`, `sql`.
- Плагины молчат, пока их нет в `plugin.data`.

## Capabilities

### New Capabilities

- `result-encoder`: JSON, YAML, XML и BASE64 по пути в параметрах, до или после провайдера
- `grid-excel`: xlsx из строк результата по `jsonbc`, с форматом колонки, стилем шапки и метаданными книги
- `file-to-json`: csv, xlsx и dbf из upload в страницы JSON, дальше запрос идёт провайдеру
- `s3-storage`: файл в корзину по `cv_file_guid`, удаление и откат при ошибке провайдера
- `assets-storage`: файл в каталог или S3, метаданные в поле формы, отдача по ключу
- `module-storage`: zip модуля по `config.json` в `/{name}/{version}`
- `meta-patcher`: сборка zip патча и регистрация запросом; скачивание и удаление по `ck_id`
- `opa-render`: локальный `opa eval` и подстановка `result.*.bindings`
- `uspo-integration`: постановка, опрос статуса и снятие отчёта на приёмнике USPO
- `report-integration`: выполнение, удаление и скачивание отчёта Essence через HTTP приёмника

### Modified Capabilities

## Impact

- Новые модули `plugins/<name>`, `go.work`. Загрузчик `ungate` и `share/plugin` не меняются.
- Для xlsx и S3 понадобятся зависимости только в модулях этих плагинов.
- Предположение: переносим только data-плагины fork. Деревья `dbms*`, кластер и admin Node вне скоупа.

## Вне скоупа

- Уже есть: `prepare_query`, `pq_default_pagination`, `json_row_column_extractor`, `database_provider`, `essence_context`, `core_auth_pg`, `probe`, `mock`.
- Liquibase `dbms`, `dbms_session`, `dbms_integration`, `dbms_bpmn_integration`.
- Хранилище патча `dir` и кластерное оповещение после отдачи zip. Выгрузка строк и gradle-обвязка входят в zip.
- Разбор multipart в HTTP `ungate`. Плагины читают файлы из `Params["files"]`.
- Кодировки csv и dbf кроме UTF-8.
- Кластер, admin HTTP и sqlite шлюза из Node.
- Второй логгер, ORM, новый тип плагина.
