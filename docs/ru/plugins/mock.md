# mock

- Тип: Context
- Папка: `plugins/mock_context`

Тестовый контекст без параметров класса. По имени запроса отдаёт фиксированный ответ или перенаправляет выполнение на провайдер. `ParamsInfo` дополняется описанием `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize` и `lvlLogger` с записи context.

## Запросы

| Имя | Поведение |
| --- | --- |
| `STREAM` | Поток из 10 записей `msg`, `uuid`, `date` |
| `SINGLE` | Одна запись |
| `FILE` | Файл `example.json` |
| `ERROR` | Ошибка шлюза 500 `Test error` |
| `FAULT` | ProcessError 999 `Test error` |
| `DB_SINGLE` | Провайдер `mock_database`, `select 1, now(), '{}'::jsonb` |
| `DB_STREAM` | Провайдер `mock_database`, `select * from t_query` |
| `DB_PREPARE_QUERY` | Провайдер `mock_database`, SQL с макросами `&FILTER`, `&SORT`, `&OFFSET`, `&FETCH` |
| `MOCK_AUTH` | Провайдер `mock_auth` |
| иное | Пустой результат |

Имена провайдеров `mock_database` и `mock_auth` зашиты в коде. Их нужно объявить в `plugin.provider` того же контекста.

## Пример

```yaml
plugin:
  context:
  - name: mock
    path: /mock
    plugin: mock
    parameter: {}
  provider:
  - name: mock_database
    plugin: database
    context: mock
    parameter:
      db:
        dataSource: core
  - name: mock_auth
    plugin: mock_auth
    context: mock
    parameter:
      users: |
        [{"id":"...","login":"admin_core","actions":[491]}]
```
