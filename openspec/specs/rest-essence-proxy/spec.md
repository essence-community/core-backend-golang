# rest-essence-proxy Specification

## Purpose

Вызвать HTTP-ресурс шлюза по адресу из `defaultGateUrl` и имени query и вернуть разобранное тело.

## Requirements

### Requirement: Адрес

На `sql` и `dml` провайдер SHALL запросить `defaultGateUrl` плюс тело query или `modifyMethod`. В query SHALL быть `session` текущей сессии. Метод SHALL совпадать с входящим. Заголовки `content-type` и `cookie` SHALL копироваться. Имена из `includeHeaderIn` через запятую SHALL копироваться дополнительно. Multipart SHALL собираться из файлов и полей. Для GET тело SHALL NOT отправляться. Пустые тело query и `modifyMethod` SHALL дать ошибку 101.

#### Scenario: Путь query

- **WHEN** тело query равно `iface/list` и задан идентификатор сессии
- **THEN** URL заканчивается на `iface/list` и содержит `session` этой сессии

#### Scenario: Пустое тело

- **WHEN** тело query и `modifyMethod` пусты
- **THEN** внешний вызов не начинается и код ошибки 101

### Requirement: Текстовый ответ

Статус 403 SHALL дать `REQUIRED_AUTH`. `Content-Type`, начинающийся с `application/json`, `application/xml` или `text/`, SHALL стать строками. JSON SHALL быть разобранным значением. Иной текстовый тип SHALL быть одной строкой `response_data`. Одна строка JSON с `statusCode` и `error` SHALL быть ошибкой.

#### Scenario: JSON-массив

- **WHEN** внешний ответ `application/json` и тело — массив из двух объектов
- **THEN** результат — эти две строки

#### Scenario: Запрет

- **WHEN** внешний статус 403
- **THEN** ответ `REQUIRED_AUTH`

### Requirement: Прочее тело и заголовки

Иной `Content-Type` SHALL уйти клиенту, разбор строк SHALL прекратиться. Имена из `includeHeaderOut` SHALL попасть в дополнительные заголовки. Имена из `excludeHeaderOut` SHALL не попасть в ответ клиенту.

#### Scenario: Не текст

- **WHEN** `Content-Type` начинается с `application/octet-stream`
- **THEN** тело уходит клиенту и строк результата нет

#### Scenario: Заголовок наружу

- **WHEN** `includeHeaderOut` содержит имя, которое есть в ответе, и тело JSON
- **THEN** это имя есть в дополнительных заголовках результата

### Requirement: Таймаут и прокси

Таймаут SHALL быть `timeout` секунд, иначе 660. Непустой `proxy` SHALL быть адресом исходящего прокси: URL или JSON. Непустой `httpsAgent` SHALL быть JSON TLS: `rejectUnauthorized` false отключает проверку сертификата сервера, `ca`, `cert` и `key` читаются как путь к файлу или как сам сертификат либо ключ. Ошибка сети, кроме 403, SHALL дать ошибку вызова внешнего сервиса.

#### Scenario: Таймаут задан

- **WHEN** `timeout` равен `10` и сервис не отвечает
- **THEN** ожидание обрывается через 10 секунд ошибкой вызова
