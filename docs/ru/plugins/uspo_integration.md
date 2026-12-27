# uspo_integration

- Тип: Data
- Папка: `plugins/uspo_integration_data`

Интеграция с сервером отчётов УСПО.

Имя запроса `queryNotification` и single: из входящего JSON берётся сессия, в query пишется JSON уведомления (`export_excel` URL или коды `47`/`50`). Сессия из сообщения принимается, если своей нет.

Если во входе есть `exportexcel`, плагин ставит выгрузку Excel и возвращает URL `prefixPath/queueId/session`.

Single с `service.cv_action`:

- `I` — нужны `ck_d_format`, `ck_report`, `cl_online`. POST `{urlReceiver}/accept`. Для `cl_online` статус опрашивается. Ответ: `ck_id`, `cv_url`, `cv_error`.
- `D` — POST `{urlReceiver}/queue-delete`.

Пустой `ck_d_format` при вставке возвращает ошибку `900` без исключения. Для `csv` в параметры кладётся `REPORT_LOCALE=en_EN`.

`httpsAgent` — JSON TLS для вызовов сервера отчётов: `rejectUnauthorized: false` отключает проверку сертификата сервера; `ca`, `cert` и `key` — путь к файлу или сам сертификат либо ключ.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `urlReceiver` | string | | URL сервера отчётов |
| `prefixPath` | string | | Префикс URL скачивания |
| `queryNotification` | string | | Имя запроса callback уведомления |
| `callBackUrl` | string | | URL callback шлюза |
| `exportUrl` | string | | Идентификатор отчёта выгрузки Excel |
| `maxExcelRows` | integer | 50000 | Лимит строк Excel |
| `httpsAgent` | long_string | | JSON TLS: сертификаты или `rejectUnauthorized: false` |

## Пример

```yaml
plugin:
  data:
  - name: uspo
    plugin: uspo_integration
    context: essence
    provider: meta
    parameter:
      urlReceiver: http://print:8080
      prefixPath: /reports
      callBackUrl: http://ungate:8080/api
      queryNotification: ReportNotify
      maxExcelRows: 50000
```
