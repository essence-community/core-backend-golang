# meta-patcher Specification

## Purpose

На `file` и `getfile` собрать zip патча, зарегистрировать его текстом запроса и отдать вложением. Скачивание и удаление идут по `ck_id`.

## Requirements

### Requirement: Сборка патча

Без `json` плагин SHALL вернуть ошибку и не трогать соединение. На `file` или `getfile`, если `cv_action` не `download`, плагин SHALL собрать zip: `liquibase.properties`, `db.changelog.xml` и changelog каталога. Каталог SHALL быть `integr` для `integration`, `user` для `auth`, `report` для `report`, иначе `meta`. Zip SHALL сохраниться, затем SHALL выполниться текст текущего запроса через соединение. Ответ SHALL быть вложением zip.

#### Scenario: Meta

- **WHEN** действие `file`, `json` задан и `cv_action` не `integration`, `auth`, `report` и не `download`
- **THEN** ответ — zip с `liquibase.properties`, а текст запроса выполнен один раз

#### Scenario: Страница

- **WHEN** действие `file` и в `data` задан `cct_page`
- **THEN** в zip есть `meta/page` с SQL этой страницы, а текст запроса всё равно выполнен

#### Scenario: Нет json

- **WHEN** параметр `json` пуст
- **THEN** ошибка сообщает, что параметр `json` не найден, и соединение не вызывается

### Requirement: Файл патча

На `dml` при `cv_action` `D` плагин SHALL удалить сохранённый файл по `data.ck_id`. На `file` или `getfile` при `cv_action` `download` и заданном `ck_id` SHALL вернуть байты файла.

#### Scenario: Скачивание

- **WHEN** действие `file`, `cv_action` равен `download` и `ck_id` задан
- **THEN** результат содержит байты сохранённого патча

#### Scenario: Удаление

- **WHEN** действие `dml` и `cv_action` равен `D`
- **THEN** файл с этим `ck_id` удалён из хранилища
