# integration

- Тип: Provider
- Папка: `plugins/integration_provider`

Выполняет цепочку интеграционного интерфейса. Postgres и Oracle выбираются по типу `db.dataSource`.

`InitContext` открывает соединение и пишет в query обход родителей: CTE в Postgres, `CONNECT BY` в Oracle. Затем читает строки цепочки. Для `auth` из кэша контекста цепочка берётся из `ResponseMetadata.interface`, обход не пишется. Нет строк — `NOTFOUND_QUERY`.

Дальше шаги идут от текущего интерфейса к родителям. На шаге выполняется `cc_request`. Если первая строка содержит `result`, JSON разбирается:

- `cv_error` возвращает эту строку и останавливает цепочку
- при `cv_url_request` вызывается внешний сервис, в параметры попадают `json_response` и `headers_response`
- без URL строка `result` становится промежуточным ответом, цепочка идёт дальше

Если после `cc_request` ответа-потока нет и задан `cc_response`, выполняется `cc_response` с `cv_url_response`. Шаг без колонки `result` отдаёт поток SQL и обрывает цепочку.

Внешний вызов по умолчанию `POST`, тело из `body`, таймаут `timeout` в миллисекундах. В URL добавляется `session`. Ошибка сети — `Ошибка вызова внешнего сервиса`. `httpsAgent` — JSON TLS: `rejectUnauthorized: false` отключает проверку сертификата сервера; `ca`, `cert` и `key` — путь к файлу или сам сертификат либо ключ.

## Параметры

| Ключ | Тип | Обязательный | По умолчанию | Описание |
| --- | --- | --- | --- | --- |
| `db.dataSource` | string | да | | Имя источника данных |
| `proxy` | string | нет | | URL прокси или JSON с `host`, `port`, `auth` |
| `timeout` | integer | нет | 660000 | Таймаут внешнего вызова, миллисекунды |
| `httpsAgent` | long_string | нет | | JSON TLS: сертификаты или `rejectUnauthorized: false` |

## Пример

```yaml
plugin:
  provider:
  - name: integration
    plugin: integration
    context: integration
    parameter:
      db:
        dataSource: core
      timeout: 660000
```
