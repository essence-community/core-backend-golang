# core_notification

- Тип: Event
- Папка: `plugins/core_notification_event`

Доставляет уведомления пользователям с открытым WebSocket.

Периодически (`timeoutTimer`, по умолчанию 5 секунд) и при LISTEN `t_notification` на Postgres читает неотправленные уведомления. На Postgres — `pkg_json_notification.f_get_notification` по списку пользователей WS. На Oracle — строки `t_notification` в окне `sysdate`, только для пользователей WS.

Сообщение `cv_message`:

| Поле | Событие клиенту | `cl_sent` |
| --- | --- | --- |
| `export_excel` | `export_excel`, URL | 2 |
| `reloadpageobject` | `reloadpageobject` | 2 |
| иначе | `notification` | 2 |

Пустое сообщение помечается отправленным без рассылки. Статус пишется через `f_modify_notification`.

`authProvider` ограничивает список пользователей WS провайдером сессии.

## Параметры

| Ключ | Тип | Обязательный | По умолчанию | Описание |
| --- | --- | --- | --- | --- |
| `db.dataSource` | string | да | | Источник Postgres или Oracle |
| `authProvider` | string | нет | | Имя провайдера авторизации |
| `timeoutTimer` | integer | нет | 5 | Период опроса в секундах |

## Пример

```yaml
plugin:
  event:
  - name: notification
    plugin: core_notification
    parameter:
      db:
        dataSource: core
      authProvider: core_auth
      timeoutTimer: 5
```
