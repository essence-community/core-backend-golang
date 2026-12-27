# check_essence_update

- Тип: Event
- Папка: `plugins/check_essence_update_event`

Следит за `s_mt.t_page_update_history` и вызывает `share.ReloadEssence`, если появились строки новее метки. Нужен Postgres.

При старте метка — `CURRENT_TIMESTAMP`. Дальше опрос с периодом `timeoutTimer` в миллисекундах. `enableListen: true` дополнительно слушает канал `events` и проверяет историю при изменении `t_page_update_history`.

После обработки метка сдвигается на `ct_change` последней строки.

## Параметры

| Ключ | Тип | Обязательный | По умолчанию | Описание |
| --- | --- | --- | --- | --- |
| `db.dataSource` | string | да | | Источник Postgres |
| `timeoutTimer` | integer | нет | 5000 | Период опроса в миллисекундах |
| `enableListen` | boolean | нет | false | Постоянный LISTEN |

## Пример

```yaml
plugin:
  event:
  - name: essence_update
    plugin: check_essence_update
    parameter:
      db:
        dataSource: core
      timeoutTimer: 5000
      enableListen: true
```
