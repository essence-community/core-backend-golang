# module-storage Specification

## Purpose

Принять zip модуля на upload, разложить его в каталог или S3 и удалить версию по dml.

## Requirements

### Requirement: Загрузка zip

На `upload` плагин SHALL требовать `json` и zip с `config.json`. Файлы из `files` SHALL лечь в `/{name}/{version}` хранилища `cvTypeStorage` (`dir`, `aws` или `riak`). Туда же SHALL быть записан `module.zip`. В `json` SHALL появиться `cv_name`, `cv_version`, `cv_version_api`, `cc_manifest` и `cc_config`. Результат плагин SHALL не подменять.

#### Scenario: Zip в каталог

- **WHEN** действие `upload`, `cvTypeStorage` равен `dir` и zip содержит `config.json` с именем и версией
- **THEN** файл из списка лежит в `/{name}/{version}`, в `json` есть `cv_name`, провайдер вызывается

#### Scenario: Нет config.json

- **WHEN** действие `upload` и в zip нет `config.json`
- **THEN** ошибка сообщает, что `config.json` не найден

#### Scenario: Нет файла

- **WHEN** действие `upload` и в теле нет файлов
- **THEN** ошибка сообщает, что тело файла не найдено

### Requirement: Удаление версии

На `dml`, если `service.cv_action` равен `D`, плагин SHALL удалить путь `/{cv_name}/{cv_version}`.

#### Scenario: Удаление

- **WHEN** действие `dml`, `cv_action` равен `D`, заданы `cv_name` и `cv_version`
- **THEN** этот путь в хранилище удалён
