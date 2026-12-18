# file-to-json Specification

## Purpose

На действии upload разобрать приложенные csv, xlsx и dbf в строки и положить их в JSON запроса до провайдера.

## Requirements

### Requirement: Разбор файла

На `upload` плагин SHALL требовать параметр `json` и файлы. Файл `.csv`, `.xlsx` или `.dbf` SHALL быть разобран в страницы. Колонки именуются как в Excel (`A`, `B`, …). Разделитель csv — `cvCsvDelimiter`, по умолчанию `;`. Успех SHALL дописать в `json` `cv_file_guid`, имя, mime и `page` и SHALL не подменять результат: запрос идёт провайдеру.

#### Scenario: CSV

- **WHEN** действие `upload`, `json` задан и приложен `.csv` из двух строк
- **THEN** в `json` есть страница с колонкой `A`, а результат плагина пуст

#### Scenario: Нет файла

- **WHEN** действие `upload` и в теле нет файлов
- **THEN** ошибка сообщает, что тело файла не найдено

### Requirement: Нет json

Без параметра `json` на `upload` плагин SHALL вернуть ошибку и не читать файлы.

#### Scenario: Пустой json

- **WHEN** действие `upload` и `json` пуст
- **THEN** ошибка сообщает, что параметр `json` не найден

### Requirement: Повторный разбор и удаление

На `dml` при `cv_action` `D` плагин SHALL удалить сохранённый файл по `data.cv_file_guid` и не подменять результат. На другом `dml` с этим идентификатором SHALL снова разобрать сохранённый файл в `json`.

#### Scenario: Удаление

- **WHEN** действие `dml` и `cv_action` равен `D`
- **THEN** файл с `cv_file_guid` больше не хранится, провайдер вызывается
