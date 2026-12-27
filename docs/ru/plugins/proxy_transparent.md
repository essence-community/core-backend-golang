# proxy_transparent

- Тип: Provider
- Папка: `plugins/proxy_transparent_provider`

Прозрачный HTTP-прокси на другой шлюз. Метод, query-параметры и заголовки запроса копируются. Не копируются `Content-Encoding`, `Content-Length`, `Transfer-Encoding`.

Тело: multipart собирается заново из полей `action`, `session`, `provider`, `query`, `plugin` и файлов; urlencoded — из тех же полей; иначе уходит JSON параметров.

JSON-ответ разбирается как ответ шлюза: при `success: false` и `err_code` возвращается ошибка; строки берутся из `data`. Не-JSON отдаётся как сырой ответ с кодом и заголовками.

Ошибка URL или вызова — `AUTH_CALL_REMOTE`.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `gateUrl` | string | | URL целевого шлюза |
| `timeout` | integer | 660 | Таймаут в секундах |

## Пример

```yaml
plugin:
  provider:
  - name: remote_gate
    plugin: proxy_transparent
    context: essence
    parameter:
      gateUrl: http://other-gate:8080/api
      timeout: 60
```
