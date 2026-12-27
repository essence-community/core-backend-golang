# core_semaphore

- Тип: Event
- Папка: `plugins/core_semaphore_event`

Читает маску GUI из `t_semaphore` (`ck_id = 'GUI_blocked'`) и вызывает `share.SetMask`. Значение не `0` блокирует интерфейс.

При старте строка читается сразу. Нет строки или ошибка чтения — повтор через 1 секунду.

Postgres: LISTEN `events`, изменение `t_semaphore` применяет `cn_value` из payload или перечитывает таблицу. Обрыв LISTEN — переподключение через 15 секунд.

Oracle: опрос каждые 5 секунд.

## Параметры

| Ключ | Тип | Обязательный | Описание |
| --- | --- | --- | --- |
| `db.dataSource` | string | да | Источник Postgres или Oracle |

## Пример

```yaml
plugin:
  event:
  - name: semaphore
    plugin: core_semaphore
    parameter:
      db:
        dataSource: core
```
