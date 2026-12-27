# rest_essence_proxy

- Тип: Provider
- Папка: `plugins/rest_essence_proxy_provider`

Прокси к REST API Essence. Путь берётся из тела запроса, иначе из `modifyMethod`. Пустой путь — `REQUIRED_PARAM`. К URL добавляется `session` текущей сессии.

По умолчанию метод GET. Копируются `Content-Type`, `Cookie` и заголовки из `includeHeaderIn`. Multipart пересобирается из файлов и параметров.

Ответ 403 — `REQUIRED_AUTH`. JSON-массив отдаётся как строки; объект с `statusCode` и `error` становится ошибкой. XML и `text/*` кладутся в `response_data`. Остальное — сырой ответ.

`proxy` — URL или JSON с полем `url`. `httpsAgent` — JSON: `rejectUnauthorized: false` отключает проверку сертификата сервера; `ca`, `cert` и `key` — путь к файлу или сам сертификат либо ключ; `passphrase` снимает пароль с ключа.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `defaultGateUrl` | string | | Базовый URL |
| `timeout` | integer | 660 | Таймаут в секундах |
| `includeHeaderIn` | string | | Заголовки запроса через запятую |
| `includeHeaderOut` | string | | Заголовки ответа, которые копируются в ответ шлюза |
| `excludeHeaderOut` | string | | Заголовки ответа, которые не копируются при сыром ответе |
| `proxy` | string | | HTTP-прокси |
| `httpsAgent` | long_string | | JSON TLS: сертификаты или `rejectUnauthorized: false` |

## Пример

```yaml
plugin:
  provider:
  - name: essence_rest
    plugin: rest_essence_proxy
    context: essence
    parameter:
      defaultGateUrl: http://essence:8080/api
      includeHeaderIn: Authorization,X-Request-Id
```
