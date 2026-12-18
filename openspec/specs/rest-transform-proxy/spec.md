# rest-transform-proxy Specification

## Purpose

Собрать HTTP-запрос из тела query и параметров провайдера и вернуть разобранный ответ.

## Requirements

### Requirement: Конфиг запроса

На `sql` и `dml` провайдер SHALL выполнить тело query как выражение QuickJS. Значение SHALL задавать `url`, `method`, `headers`, `json` или `form` или `formData`, `timeout`. Ошибка синтаксиса и пустые тело с `modifyMethod` SHALL дать ошибку 101. Незаданный `url` SHALL собираться из `defaultGateUrl` и имени query. Пары `extraParam` и `extraHeaderIn` SHALL дополнять вызов. Заголовки из `defaultIncludeHeader` SHALL копироваться из запроса. Для GET тело SHALL NOT отправляться.

#### Scenario: URL из конфига

- **WHEN** выражение возвращает `url`, `method` `POST` и `json`
- **THEN** уходит POST на этот URL с этим JSON

#### Scenario: Пустое тело

- **WHEN** тело query и `modifyMethod` пусты
- **THEN** внешний вызов не начинается и код ошибки 101

### Requirement: Разбор ответа

`resultPath` SHALL взять вложенное значение. `resultParse`, `resultRowParse` и `breakResult` SHALL быть выражениями QuickJS. `proxyResult` истинен SHALL отдать тело клиенту и прекратить разбор. `typeResult` SHALL задать тип результата, если указан. `breakResult` с истинным итогом SHALL прекратить цепочку и вернуть текущие строки. Статус и сеть SHALL давать ошибку вызова, статус 403 — `REQUIRED_AUTH`.

#### Scenario: Путь результата

- **WHEN** ответ JSON — объект, а `resultPath` указывает на массив
- **THEN** строки результата — элементы этого массива

#### Scenario: Прокси тела

- **WHEN** в конфиге `proxyResult` истинен
- **THEN** тело ответа уходит клиенту и строк результата нет

### Requirement: Таймаут

Таймаут конфига SHALL перекрывать параметр провайдера. Иначе SHALL действовать `timeout` провайдера в секундах, по умолчанию 660. Непустой `proxy` и `httpsAgent` провайдера SHALL применяться, если конфиг их не задал.

#### Scenario: Таймаут конфига

- **WHEN** у провайдера `timeout` 660, а в теле query `timeout` 1000
- **THEN** ожидание этого вызова одна секунда
