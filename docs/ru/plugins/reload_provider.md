# reload_provider

- Тип: Scheduler
- Папка: `plugins/reload_provider_scheduler`

По расписанию сбрасывает экземпляр провайдера: `share.DropProvider(contextName, providerName)`. Следующий запрос создаст провайдер заново.

Задание выполняется только если в записи scheduler `enable: true` и задан `cron`. Секунды в cron необязательны. Для кластера на записи можно указать [`shedlock`](../README.md#shedlock): источник Postgres, таблица и поля блокировки. Секция не кладётся в `parameter`.

## Параметры

| Ключ | Тип | Обязательный | Описание |
| --- | --- | --- | --- |
| `providerName` | string | да | Имя экземпляра провайдера |
| `contextName` | string | да | Имя контекста |

`ParamsInfo` класса дополняется описанием `shedlock`. В YAML секция остаётся на записи scheduler, не в `parameter`.

## Пример

```yaml
plugin:
  scheduler:
  - name: reload_meta
    plugin: reload_provider
    enable: true
    cron: "0 */10 * * * *"
    shedlock:
      db:
        dataSource: core
      table: s_mt.t_lock
      idField: ck_id
      hostField: cv_host
      dateField: ct_lock
      lockInterval: 5m
    parameter:
      providerName: meta
      contextName: essence
```
