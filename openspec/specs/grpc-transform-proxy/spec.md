# grpc-transform-proxy Specification

## Purpose

Вызвать метод gRPC, описанный телом query, по proto провайдера.

## Requirements

### Requirement: Старт

При старте провайдер SHALL загрузить proto из пути `proto` или из текста, если пути нет. `typeCredentials` `ssl` SHALL требовать `privateKey` и `certChain` (путь или текст). Иное значение SHALL открывать канал без TLS. `host` и `port` обязательны. Ошибка загрузки proto SHALL остановить старт.

#### Scenario: Proto файлом

- **WHEN** `proto` — существующий путь и `typeCredentials` не `ssl`
- **THEN** провайдер стартует и канал без TLS

#### Scenario: Нет ключа SSL

- **WHEN** `typeCredentials` равен `ssl` и `privateKey` пуст
- **THEN** старт завершается ошибкой

### Requirement: Вызов

На `sql` и `dml` провайдер SHALL выполнить тело query как выражение QuickJS. Значение SHALL содержать `package`, `service`, `method` и `args`. Клиент SHALL быть `package.service` на `host:port`. Нет сервиса, нет метода, пустое тело и ошибка синтаксиса SHALL дать ошибку 101. Файл в `args` (`path` и `originalFilename`) SHALL уйти байтами. `streamResponse` SHALL собрать поток в строки, иначе один ответ. Таймаут SHALL быть `timeout` секунд, иначе 660.

#### Scenario: Унарный метод

- **WHEN** конфиг указывает существующие пакет, сервис и метод и `streamResponse` ложен
- **THEN** результат — ответ этого метода одной или несколькими строками по форме ответа

#### Scenario: Нет метода

- **WHEN** сервис найден, а `method` в нём нет
- **THEN** код ошибки 101 и вызов не отправляется

### Requirement: Разбор и кэш

`resultParse` и `resultRowParse` SHALL быть выражениями QuickJS и SHALL заменять список строк и каждую строку. Непустой `checkServerIdentity` SHALL быть выражением QuickJS с `hostname` и `cert`: строка или `false` отклоняют сертификат. `cacheClient` истинен (значение по умолчанию) SHALL переиспользовать клиент пары пакет и сервис. Ложь SHALL создавать клиент на вызов.

#### Scenario: Повтор того же сервиса

- **WHEN** `cacheClient` истинен и два запроса зовут один `package.service`
- **THEN** второй запрос не загружает proto заново и использует тот же клиент
