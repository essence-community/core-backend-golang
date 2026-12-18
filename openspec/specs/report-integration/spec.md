# report-integration Specification

## Purpose

На dml поставить или снять отчёт Essence через HTTP приёмника. `exportexcel` ставит задание печати, `file` забирает файл очереди.

## Requirements

### Requirement: Выполнение отчёта

Пустой `json` SHALL оставлять запрос провайдеру, в том числе если задан `exportexcel`. Иначе при `exportexcel` плагин SHALL отправить задание печати на `{urlReceiver}/execute` и вернуть `ck_id` и `cv_url_response`. На `dml` при `cv_action` `i` без `ck_d_format` SHALL вернуть `ck_id` null и `cv_error` `900` без HTTP. Без `ck_report` или `cl_online` SHALL вернуть ошибку. Иначе тело с `ck_format`, `ck_report` и `cl_online` SHALL уйти на `/execute`.

#### Scenario: Нет формата

- **WHEN** действие `dml`, `cv_action` равен `i` и `ck_d_format` пуст
- **THEN** одна строка с пустым `ck_id` и `cv_error` `900`, HTTP к приёмнику нет

#### Scenario: Execute

- **WHEN** действие `dml`, `cv_action` равен `i` и заданы формат, `ck_report` и `cl_online`
- **THEN** запрос уходит на `{urlReceiver}/execute`, в ответе есть `ck_id` приёмника

### Requirement: Снятие и файл

На `dml` при `cv_action` `d` плагин SHALL вызвать `DELETE {urlReceiver}/execute` с `ck_queue`. На `file` SHALL запросить `{urlReceiver}/store` и вернуть байты.

#### Scenario: Удаление очереди

- **WHEN** действие `dml` и `cv_action` равен `d`
- **THEN** на приёмник уходит `DELETE` с `ck_id` очереди

#### Scenario: Файл очереди

- **WHEN** действие `file` и в `json` есть `ck_id` или `ck_queue`
- **THEN** результат содержит байты ответа `/store`

### Requirement: Пустой json

Без `json` плагин SHALL ничего не подменять.

#### Scenario: Нет json

- **WHEN** параметр `json` пуст и `exportexcel` не задан
- **THEN** результат плагина пуст и запрос идёт провайдеру
