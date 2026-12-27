# database

- Тип: Provider
- Папка: `plugins/database_provider`

Выполняет SQL тела запроса на источнике Postgres или Oracle. Имя источника — `db.dataSource` из корневого списка [`dataSource`](../datasource.md). Соединение открывается в `InitContext` и пишется в query.

`ProcessSingle` при заданном `timeout` ограничивает выполнение. `ProcessStream` идёт по контексту запроса без этого таймаута.

При `core: true` провайдер сверяет хеши `pkg_json_user` (`hash_user`, `hash_user_action`, `hash_user_department`) с кэшем сессий. Если хеши устарели, из хранилища сессий читаются все пользователи и вызываются процедуры временных таблиц авторизации Core. Хранилище сессий должно уметь `LoadAllUsers`.

## Параметры

| Ключ | Тип | Обязательный | По умолчанию | Описание |
| --- | --- | --- | --- | --- |
| `db.dataSource` | string | да | | Имя источника данных |
| `timeout` | string | нет | | Таймаут single-запроса, длительность вроде `30m` |
| `core` | boolean | нет | false | Инициализация временных таблиц Core |

Если `timeout` задан и не разобран, берётся 30 минут.

## Пример

```yaml
plugin:
  provider:
  - name: meta
    plugin: database
    context: essence
    parameter:
      db:
        dataSource: core
      core: true
      timeout: 5m
```
