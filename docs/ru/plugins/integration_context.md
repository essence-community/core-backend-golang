# integration_context

- Тип: Context
- Папка: `plugins/integration_context`

Контекст интеграционных интерфейсов. Имя запроса ищется в `t_interface` без учёта регистра. Поддерживаются Postgres и Oracle.

Кэш включён по умолчанию: при `Init` читается `select q.* from t_interface q`. `disableCache: true` отключает снимок, тогда каждый запрос читает строку по `ck_id`.

Для обычного интерфейса нужна сессия и действие `cn_action` в списке действий. Тип `auth` сессию не требует. Обход родителей в тело query контекст не пишет: его ставит провайдер `integration` в `InitContext`. В кэше для `auth` тело берётся из `cc_request`.

Действие по `ck_d_interface`:

| Тип | Действие шлюза |
| --- | --- |
| `select`, `streamselect` | stream |
| `dml`, `streamdml` | single |
| `auth` | auth |
| `file`, `file_download` | download |
| `upload`, `file_upload` | upload |

Строка интерфейса кладётся в `ResponseMetadata.interface`. Цепочку `cc_request` / `cc_response` выполняет провайдер `integration`.

## Параметры

| Ключ | Тип | Обязательный | По умолчанию | Описание |
| --- | --- | --- | --- | --- |
| `db.dataSource` | string | да | | Имя источника данных |
| `disableCache` | boolean | нет | false | Не кэшировать `t_interface` |

`ParamsInfo` класса дополняется описанием `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize` и `lvlLogger`. В YAML они остаются на записи context.

## Пример

```yaml
plugin:
  context:
  - name: integration
    path: /integration
    plugin: integration_context
    parameter:
      db:
        dataSource: core
      disableCache: false
```
