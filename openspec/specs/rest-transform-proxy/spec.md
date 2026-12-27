# rest-transform-proxy Specification

## Purpose

Собрать HTTP-запрос из тела query и параметров провайдера и вернуть разобранный ответ.

## Requirements

### Requirement: Конфиг запроса

На `sql` и `dml` провайдер SHALL выполнить тело query как выражение QuickJS. Значение SHALL задавать `url`, `method`, `headers`, `json` или `form` или `formData`, `timeout`. Ошибка синтаксиса и пустые тело с `modifyMethod` SHALL дать ошибку 101. Незаданный `url` SHALL собираться из `defaultGateUrl` и имени query. Пары `extraParam` и `extraHeaderIn` SHALL дополнять вызов. Заголовки из `defaultIncludeHeader` SHALL копироваться из запроса. Для GET тело SHALL NOT отправляться. Выражения SHALL видеть `callRequest(config, name)`: функция SHALL выполнить вложенный вызов и вернуть массив строк. Повтор с тем же непустым `name` SHALL вернуть сохранённый ответ без нового вызова.

#### Scenario: URL из конфига

- **WHEN** выражение возвращает `url`, `method` `POST` и `json`
- **THEN** уходит POST на этот URL с этим JSON

#### Scenario: Вложенный вызов

- **WHEN** тело query вызывает `callRequest` с конфигом и именем, затем повторяет вызов с тем же именем
- **THEN** второй вызов возвращает сохранённый ответ, внешний запрос уходит один раз

#### Scenario: Пустое тело

- **WHEN** тело query и `modifyMethod` пусты
- **THEN** внешний вызов не начинается и код ошибки 101

### Requirement: Разбор ответа

`resultPath` SHALL взять вложенное значение. `resultParse`, `resultRowParse` и `breakResult` SHALL быть выражениями QuickJS и SHALL видеть статус ответа в `jt_response_status` и заголовки ответа в `jt_response_headers`. `resultParseAsync`, `resultRowParseAsync` и `breakResultAsync` SHALL выполняться так же, как поля без суффикса `Async`. `resultRowParse` SHALL выполняться для каждой строки массива и SHALL видеть строку в `jt_result_row` и индекс в `jt_result_row_index`. `proxyResult` истинен SHALL отдать клиенту тело, статус и заголовки ответа, кроме `Date` и `Host`, и прекратить разбор. `typeResult` SHALL задать тип результата, если указан. `breakResult` с истинным итогом SHALL прекратить цепочку и вернуть текущие строки. `breakExecute` и `breakExecuteAsync` с истинным итогом SHALL не вызывать внешний сервис и SHALL вернуть значение выражения. Ошибка сети SHALL давать ошибку вызова. Статус ответа, включая 403 и коды от 400, SHALL NOT сам по себе завершать вызов ошибкой.

#### Scenario: Путь результата

- **WHEN** ответ JSON — объект, а `resultPath` указывает на массив
- **THEN** строки результата — элементы этого массива

#### Scenario: Разбор строки

- **WHEN** результат — массив и задан `resultRowParse`
- **THEN** каждая строка заменяется значением выражения

#### Scenario: Прокси тела

- **WHEN** в конфиге `proxyResult` истинен
- **THEN** тело, статус и заголовки ответа уходят клиенту и строк результата нет

#### Scenario: Статус 403

- **WHEN** внешний сервис отвечает 403 и JSON-телом
- **THEN** результат — это тело, ошибка `REQUIRED_AUTH` не возвращается

### Requirement: Таймаут

Таймаут конфига SHALL перекрывать параметр провайдера. Иначе SHALL действовать `timeout` провайдера в секундах, по умолчанию 660. Непустой `proxy` и `httpsAgent` провайдера SHALL применяться, если конфиг их не задал. После разбора тела query `httpsAgent` SHALL браться из объекта вызова, если он там есть: JSON-строка или объект. Иначе SHALL применяться `httpsAgent` из настроек провайдера. `httpsAgent` SHALL быть JSON TLS: `rejectUnauthorized` false отключает проверку сертификата сервера, `ca`, `cert` и `key` читаются как путь к файлу или как сам сертификат либо ключ.

#### Scenario: Таймаут конфига

- **WHEN** у провайдера `timeout` 660, а в теле query `timeout` 1000
- **THEN** ожидание этого вызова одна секунда
