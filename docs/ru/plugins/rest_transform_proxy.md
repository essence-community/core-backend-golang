# rest_transform_proxy

- Тип: Provider
- Папка: `plugins/rest_transform_proxy_provider`

REST-прокси с преобразованием JS-выражением (`share/script`). Тело запроса или `modifyMethod` вычисляется в объект вызова. Пустое тело — `REQUIRED_PARAM`.

Поля объекта вызова:

| Поле | Назначение |
| --- | --- |
| `url` | URL; если пусто — `defaultGateUrl` + имя запроса |
| `method` | HTTP-метод |
| `timeout` | Таймаут вызова в миллисекундах |
| `headers` | Заголовки |
| `json` | JSON-тело |
| `form` | form-urlencoded |
| `resultPath` | Путь в JSON-ответе |
| `resultParse`, `resultParseAsync` | JS по результату |
| `resultRowParse`, `resultRowParseAsync` | JS по строке |
| `breakExecute`, `breakExecuteAsync` | Оборвать до вызова |
| `breakResult`, `breakResultAsync` | Оборвать после ответа |
| `proxyResult` | Отдать сырой ответ клиенту |
| `httpsAgent` | JSON или объект TLS этого вызова; перекрывает параметр провайдера |

В выражении доступны входные параметры и `callRequest(cfg, name)` — вложенный вызов; при том же `name` повторно возвращается сохранённый ответ. После ответа в глобальных: `rows`, `jt_result`, `jt_response_status`, `jt_response_headers`.

Если в объекте вызова после разбора есть `httpsAgent`, используется он. Иначе берётся `httpsAgent` из настроек провайдера. `rejectUnauthorized: false` отключает проверку сертификата сервера. `ca`, `cert` и `key` — путь к файлу или сам сертификат либо ключ.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `defaultGateUrl` | string | | Базовый URL |
| `timeout` | integer | 660 | Таймаут клиента в секундах |
| `defaultIncludeHeader` | string | | Заголовки входящего запроса через запятую |
| `extraParam` | long_string | | JSON query-параметров |
| `extraHeaderIn` | long_string | | JSON дополнительных заголовков |
| `httpsAgent` | long_string | | JSON TLS: сертификаты или `rejectUnauthorized: false` |

## Пример

```yaml
plugin:
  provider:
  - name: rest_xform
    plugin: rest_transform_proxy
    context: essence
    parameter:
      defaultGateUrl: http://api.example
      extraHeaderIn: '{"Accept":"application/json"}'
```
