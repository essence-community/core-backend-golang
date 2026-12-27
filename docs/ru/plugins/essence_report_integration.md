# essence_report_integration

- Тип: Data
- Папка: `plugins/essence_report_integration_data`

Интеграция с сервером отчётов Essence. Без параметра `json` ничего не делает.

Если во входе есть `exportexcel`, ставится выгрузка Excel: POST `{urlReceiver}/execute`, ответ `ck_id`, `cv_url_response`, `cv_error`.

Download читает файл отчёта по JSON.

Single:

- `I` — нужны `ck_report` и `cl_online`; пустой `ck_d_format` возвращает ошибку `900`. POST `{urlReceiver}/execute`. Ответ `ck_id`, `cv_url` (`prefixPath/id/session`), `cv_error`.
- `D` — DELETE `{urlReceiver}/execute?session&ck_queue`.

`success != true` у сервера отчётов — ошибка `-1` с `cv_message`.

В отличие от `uspo_integration` нет `queryNotification` и другой контракт receiver (`/execute`, поля `ck_format`, `cct_parameter`).

`httpsAgent` — JSON TLS для вызовов сервера отчётов: `rejectUnauthorized: false` отключает проверку сертификата сервера; `ca`, `cert` и `key` — путь к файлу или сам сертификат либо ключ.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `urlReceiver` | string | | URL сервера отчётов |
| `prefixPath` | string | | Префикс URL скачивания |
| `callBackUrl` | string | | URL callback шлюза |
| `exportUrl` | string | | Идентификатор отчёта выгрузки Excel |
| `maxExcelRows` | integer | 50000 | Лимит строк Excel |
| `httpsAgent` | long_string | | JSON TLS: сертификаты или `rejectUnauthorized: false` |

## Пример

```yaml
plugin:
  data:
  - name: reports
    plugin: essence_report_integration
    context: essence
    provider: meta
    parameter:
      urlReceiver: http://report:8080
      prefixPath: /reports
      callBackUrl: http://ungate:8080/api
```
