# uspo-integration Specification

## Purpose

На dml поставить отчёт в очередь USPO или снять его, не трогая запрос оповещения.

## Requirements

### Requirement: Постановка

Пустой `json` SHALL оставлять запрос провайдеру. На `dml`, если имя запроса не `queryNotification` и `cv_action` равен `i`, плагин SHALL вызвать `{urlReceiver}/accept` с `reportId`, `reportFormat` и `parameters`. Без `ck_d_format` SHALL вернуть `ck_id` null и `cv_error` `900` без HTTP. Без `ck_report` или `cl_online` SHALL вернуть ошибку. Успех SHALL вернуть `ck_id` очереди и `cv_url` с `prefixPath`, очередью и сессией.

#### Scenario: Нет формата

- **WHEN** действие `dml`, `cv_action` равен `i` и `ck_d_format` пуст
- **THEN** одна строка с пустым `ck_id` и `cv_error` `900`, HTTP к приёмнику нет

#### Scenario: Очередь создана

- **WHEN** действие `dml`, заданы формат, `ck_report` и `cl_online`, приёмник отвечает успехом и `queueId`
- **THEN** в строке `ck_id` равен `queueId`, тело `/accept` содержит `reportId`, `cv_url` начинается с `prefixPath`

### Requirement: Статус и выгрузка

При непустом `cl_online` плагин SHALL опросить `{urlReceiver}/status`, пока статус не перестанет быть `new` или `processing`. Если задан `exportexcel`, плагин SHALL поставить выгрузку на `/accept` и так же опросить статус.

#### Scenario: Онлайн

- **WHEN** `cl_online` непуст и `/accept` вернул `queueId`
- **THEN** плагин запрашивает `/status` этой очереди

#### Scenario: Excel

- **WHEN** задан `exportexcel` и `json` не пуст
- **THEN** на `/accept` уходит задание с `reportFormat` `xlsx`

### Requirement: Снятие и оповещение

При `cv_action` `d` плагин SHALL вызвать `{urlReceiver}/queue-delete` с `queueId`, сессией и пользователем и SHALL принять ответ только при `resultCode` успеха. На выполнении запрос `queryNotification` SHALL не перехватываться. На инициализации такого запроса плагин SHALL переписать `json` в уведомление (`cv_action` `I`, `cv_message`).

#### Scenario: Удаление очереди

- **WHEN** действие `dml` и `cv_action` равен `d`
- **THEN** на `queue-delete` уходит `ck_id` этой строки

#### Scenario: Оповещение

- **WHEN** имя запроса равно `queryNotification`
- **THEN** плагин не вызывает приёмник
