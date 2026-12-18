# assets-storage Specification

## Purpose

Сохранить вложение запроса в каталог или S3 и отдать файл по ключу после выполнения.

## Requirements

### Requirement: Сохранение

На запросе с файлами плагин SHALL записать каждый файл в `typeStorage`: `dir` — под `dirPath`, иначе S3 (`s3Url`, `s3Bucket`, `s3KeyId`, `s3SecretKey`). Каталог — первое непустое значение `dirColumn`, иначе `dirDefault`. Ключ — новый идентификатор. Без `finalOut` метаданные (`key`, `dir`, `nameFile`, `mimeType`, `size`) SHALL попасть в поле формы внутри `json` или во вход запроса. С `finalOut` SHALL вернуться список `ck_id` без вызова провайдера.

#### Scenario: Каталог

- **WHEN** `typeStorage` равен `dir`, `finalOut` ложен и в теле один файл
- **THEN** файл лежит под `dirPath`, а во входе есть поле с его ключом

#### Scenario: S3

- **WHEN** `typeStorage` равен `aws` или `riak` и в теле один файл
- **THEN** объект лежит в `s3Bucket` и в параметрах есть его ключ

### Requirement: Отдача файла

На `file` или `getfile` плагин SHALL отдать байты файла по ключу `keyFilePath`. При `cv_action` `D` или методе `DELETE` SHALL удалить этот ключ.

#### Scenario: Скачивание

- **WHEN** действие `file` и по `keyFilePath` найден ключ
- **THEN** результат содержит байты этого файла
