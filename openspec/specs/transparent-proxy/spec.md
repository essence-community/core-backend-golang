# transparent-proxy Specification

## Purpose

Переслать исходный запрос на другой шлюз и разобрать его JSON-ответ как строки результата.

## Requirements

### Requirement: Запрос

На `sql` и `dml` провайдер SHALL отправить на `gateUrl` тот же метод. Query-строка и заголовки, кроме `content-encoding`, `content-length` и `transfer-encoding`, SHALL копироваться. Multipart SHALL собираться из файлов и полей. Form-urlencoded SHALL собираться из `action`, `session`, `provider`, `query` и `plugin`. Для GET тело SHALL NOT отправляться.

#### Scenario: JSON POST

- **WHEN** метод POST, тело JSON и `gateUrl` отвечает
- **THEN** на `gateUrl` уходит тот же метод и то же тело

### Requirement: Таймаут прозрачного прокси

Таймаут SHALL быть `timeout` секунд. Пустой параметр SHALL означать 660. Непустой `httpsAgent` SHALL быть JSON TLS: `rejectUnauthorized` false отключает проверку сертификата сервера, `ca`, `cert` и `key` читаются как путь к файлу или как сам сертификат либо ключ. Ошибка сети SHALL дать ошибку вызова внешнего сервиса.

#### Scenario: Таймаут по умолчанию

- **WHEN** параметр `timeout` не задан
- **THEN** ожидание ответа не длиннее 660 секунд

#### Scenario: Сеть недоступна

- **WHEN** `gateUrl` не отвечает
- **THEN** вызывающий получает ошибку вызова внешнего сервиса

### Requirement: Ответ JSON

`Content-Type`, начинающийся с `application/json`, SHALL читаться как ответ шлюза. Элементы `data` SHALL стать строками результата. `metaData` SHALL попасть в метаданные результата. `success` ложен и задан `err_code` SHALL вернуть эту ошибку. Объект вне ключей `total`, `data`, `metaData`, `success` SHALL стать одной строкой результата.

#### Scenario: Строки data

- **WHEN** ответ JSON содержит массив `data` из двух объектов и `success` истинен
- **THEN** результат — эти две строки

#### Scenario: Ошибка шлюза

- **WHEN** ответ JSON имеет `success` ложь и непустой `err_code`
- **THEN** вызывающий получает ошибку с этим кодом и `err_text`

### Requirement: Не JSON

Иной `Content-Type` SHALL быть записан в ответ клиенту с кодом и заголовками внешнего ответа, без заголовков `date` и `host`. Дальнейшая обработка провайдера SHALL прекратиться.

#### Scenario: Файл

- **WHEN** внешний ответ имеет `Content-Type` `application/octet-stream`
- **THEN** тело ответа уходит клиенту как есть и строк результата нет
