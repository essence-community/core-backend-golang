# core_localization

- Тип: Event
- Папка: `plugins/core_localization_event`

Слушает канал Postgres `events`. Нужен источник Postgres, иначе ошибка `localization requires postgres`.

Если payload содержит таблицу с суффиксом `t_localization`, всем WebSocket-клиентам уходит JSON:

```json
[{"data": ..., "event": "localization"}]
```

Обрыв LISTEN переподключается через 15 секунд.

Уведомления: WebSocket, подпротокол `notification`, query `session`.

## Параметры

| Ключ | Тип | Обязательный | Описание |
| --- | --- | --- | --- |
| `db.dataSource` | string | да | Источник Postgres |

## Пример

```yaml
plugin:
  event:
  - name: localization
    plugin: core_localization
    parameter:
      db:
        dataSource: core
```
