# integration-provider Specification

## Purpose

Один провайдер интеграции выполняет цепочку `t_interface` на Postgres или Oracle и при необходимости вызывает внешний сервис.

## Requirements

### Requirement: Источник и тип

Провайдер `integration` SHALL открывать источник `db.dataSource`. Без ключа, если источник не открывается или его тип не postgres и не oracle, инициализация SHALL завершаться ошибкой. В `InitContext` обход `s_it.t_interface` SHALL записываться в тело query по типу соединения: Postgres — рекурсивный CTE, Oracle — `CONNECT BY`.

#### Scenario: Нет источника

- **WHEN** в параметрах провайдера нет `db.dataSource` или источник не открывается
- **THEN** инициализация провайдера завершается ошибкой

#### Scenario: Чужой тип

- **WHEN** источник открыт, но его тип не postgres и не oracle
- **THEN** инициализация провайдера завершается ошибкой

#### Scenario: Обход Postgres

- **WHEN** `InitContext` открыл соединение Postgres и это не `auth` из метаданных
- **THEN** тело query — рекурсивный CTE `s_it.t_interface`, и цепочка читается этим query

#### Scenario: Обход Oracle

- **WHEN** `InitContext` открыл соединение Oracle и это не `auth` из метаданных
- **THEN** тело query — `CONNECT BY` `s_it.t_interface`, и цепочка читается этим query

### Requirement: Цепочка интерфейса

`InitContext` SHALL открыть соединение, записать обход родителей по типу соединения и загрузить строки цепочки. Если контекст положил строку `auth` в metadata `interface` и тело query не обход, цепочка SHALL состоять из этой строки, а обход SHALL NOT записываться. Пустая выборка SHALL вернуть `NOTFOUND_QUERY`. Шаги SHALL идти в порядке выборки, от текущего интерфейса к родителям.

#### Scenario: Обход в InitContext

- **WHEN** тело query пустое или уже содержит обход родителей
- **THEN** провайдер записывает обход своего типа соединения и читает цепочку этим query

#### Scenario: Auth из метаданных

- **WHEN** metadata содержит строку интерфейса и тело query равно `cc_request`, а не обходу
- **THEN** цепочка состоит из этой строки и обход не выполняется

#### Scenario: Цепочки нет

- **WHEN** обход не вернул строк
- **THEN** провайдер возвращает `NOTFOUND_QUERY`

### Requirement: Шаг cc_request и cc_response

На шаге провайдер SHALL выполнить `cc_request`. Если первая строка не содержит непустой `result`, шаг SHALL вернуть поток SQL и остановить цепочку. Если `result` есть, JSON SHALL быть разобран. `cv_error` SHALL вернуть эту строку и остановить цепочку. Непустой URL шага SHALL вызвать внешний сервис и добавить в параметры `json_response` и `headers_response`. Без URL строка с `result` SHALL стать промежуточным ответом, и цепочка SHALL продолжиться. Если после `cc_request` потока нет и `cc_response` не пуст, SHALL выполниться `cc_response` с URL `cv_url_response`. Объекты и массивы перед `cc_response` SHALL стать JSON-строками.

#### Scenario: Обычный select

- **WHEN** `cc_request` вернул строку без `result`
- **THEN** клиент получает этот поток, и родительский шаг не выполняется

#### Scenario: cv_error

- **WHEN** JSON `result` содержит `cv_error`
- **THEN** ответ состоит из этого JSON, и следующие шаги не выполняются

#### Scenario: Внешний вызов и cc_response

- **WHEN** `result` разобран, задан URL шага и после вызова задан `cc_response`
- **THEN** внешний сервис вызывается, в параметры попадает тело ответа, затем выполняется `cc_response`

#### Scenario: Цепочка без потока

- **WHEN** каждый шаг вернул `result` без потока SQL
- **THEN** ответ — строка последнего такого шага

### Requirement: Внешний вызов

Вызов SHALL идти методом из JSON или `POST`. В URL SHALL добавиться `session`. Заголовок `Cookie` входящего запроса SHALL быть передан. Для метода не `GET` тело SHALL быть `body`, а `Content-Type` — `application/json`. Статус ответа SHALL NOT проверяться. Таймаут SHALL быть `timeout` в миллисекундах, пусто — 660000. `proxy` SHALL быть URL или JSON с `host`, `port` и `auth`. Непустой `httpsAgent` SHALL быть JSON TLS: `rejectUnauthorized` false отключает проверку сертификата сервера, `ca`, `cert` и `key` читаются как путь к файлу или как сам сертификат либо ключ. Ошибка сети SHALL вернуть `Ошибка вызова внешнего сервиса`.

#### Scenario: POST по умолчанию

- **WHEN** в JSON `result` нет `method` и задан URL
- **THEN** уходит `POST` с телом `body`

#### Scenario: Ошибка сети

- **WHEN** внешний сервис недоступен
- **THEN** провайдер возвращает ошибку `Ошибка вызова внешнего сервиса`

### Requirement: Миграция имён

`scripts/node_config_to_application.py` и `scripts/node_config_to_application.js` SHALL переводить `CorePGIntegration` и `CoreOracleIntegration`, а также имена пакетов `core-pg-integration` и `core-oracle-integration`, в плагин `integration`. `connectString`, пул и `queryTimeout` SHALL уйти в именованный `dataSource`. `proxy`, `timeout` и `httpsAgent` SHALL остаться в `parameter`. Если `httpsAgent` задан объектом, скрипт SHALL записать его JSON-строкой и SHALL сохранить `ca`, `cert` и `key` как путь или как сам сертификат.

#### Scenario: Оба провайдера Node

- **WHEN** в `t_providers` плагин `CorePGIntegration` или `CoreOracleIntegration`
- **THEN** в `application.yaml` запись получает `plugin: integration` и `parameter.db.dataSource`
