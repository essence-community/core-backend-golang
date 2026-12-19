# Tasks

## 1. plugins/encoder_data

- [x] 1.1 Модуль, `go.work`, Data-плагин `encoder`. Коды `1`–`8`, первый непустой путь из списка, `flFinal` пишет в `fvFinalPath` или вложение `file`. Проверка: `go test` в модуле на YAML, неизвестный тип и пустой путь.

## 2. plugins/grid_to_excel_data

- [x] 2.1 Модуль, `go.work`, Data-плагин `grid_to_excel`. `jsonbc.columns` даёт xlsx с форматом колонки, рамкой, автофильтром и метаданными. Пустой `jsonbc` и пустые `columns` не меняют результат. Проверка: `go test` в модуле.

## 3. plugins/extractor_file_to_json_data

- [x] 3.1 Модуль, `go.work`, Data-плагин `extractor_file_to_json`. `upload` пишет страницы в `json` и не подменяет результат. Нет файла и пустой `json` дают ошибку. Проверка: `go test` в модуле.

## 4. plugins/s3_storage_data

- [x] 4.1 Модуль, `go.work`, Data-плагин `s3_storage`. `upload` пишет объект по `cv_file_guid`, пустой `json` — ошибка, `dml` `D` удаляет этот ключ. Проверка: `go test` в модуле с подставным клиентом, без сети.

## 5. plugins/assets_storage_data

- [x] 5.1 Модуль, `go.work`, Data-плагин `assets_storage`. `dir` и S3 кладут метаданные в поле формы, `file` отдаёт байты. Проверка: `go test` в модуле на каталог, S3 и отдачу, без сети.

## 6. plugins/module_storage_data

- [x] 6.1 Модуль, `go.work`, Data-плагин `module_storage`. `upload` читает `config.json`, кладёт файлы в `/{name}/{version}` и дописывает поля в `json`. `dml` `D` удаляет эту версию. Проверка: `go test` в модуле.

## 7. plugins/patcher_data

- [x] 7.1 Модуль, `go.work`, Data-плагин `patcher`. `file` выгружает строки в changelog, кладёт gradle и регистрирует zip запросом. Без `json` ошибка, `download` отдаёт байты, `D` удаляет файл. Проверка: `go test` в модуле.

## 8. plugins/opa_render_data

- [x] 8.1 Модуль, `go.work`, Data-плагин `opa_render`. `opa eval` до провайдера пишет `jt_rego_result`, после подменяет строки, пустая политика — ошибка. Проверка: `go test` в модуле с подставной командой.

## 9. plugins/uspo_integration_data

- [x] 9.1 Модуль, `go.work`, Data-плагин `uspo_integration`. Нет формата — `900` без HTTP, `/accept` кладёт `queueId` в `ck_id` и шлёт `reportId`, `d` зовёт `queue-delete`, `queryNotification` на выполнении не перехватывается. Проверка: `go test` в модуле с подставным HTTP.

## 10. plugins/essence_report_integration_data

- [x] 10.1 Модуль, `go.work`, Data-плагин `essence_report_integration`. Нет формата — `900` без HTTP, вставка с форматом, `ck_report` и `cl_online` идёт на `/execute`, пустой `json` не подменяет запрос. Проверка: `go test` в модуле с подставным HTTP.

## Workflow follow-up

- Архив после ревью, когда задачи закрыты.
