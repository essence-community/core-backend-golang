# essence

- Тип: Context
- Папка: `plugins/essence_context`

Контекст метамодели Essence. Запросы, страницы и настройки читаются из БД. Источник Postgres; Oracle в текущей реализации не выбирается отдельно — SQL рассчитан на метамодель Core.

Без `enableCache` метаданные читаются на каждый запрос. С `enableCache` контекст держит снимок и перечитывает его при `METARESETCACHE`.

## Параметры

| Ключ | Тип | Обязательный | По умолчанию | Описание |
| --- | --- | --- | --- | --- |
| `db.dataSource` | string | да | | Имя источника данных |
| `enableCache` | boolean | нет | false | Кэш метаданных |
| `headerPrefixSetting` | string | нет | `ESSENCE-` | Префикс заголовков, которые попадают в `MTGETSYSSETTINGS` |

`ParamsInfo` класса дополняется описанием `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize` и `lvlLogger`. В YAML они остаются на записи context.

## Служебные запросы

| Имя | Назначение |
| --- | --- |
| `GETMETAMODELPAGE` | Дочерние объекты страницы, `json.filter.ck_page` |
| `GETMETAMODELPAGE2.0` | Страница целиком: `children`, `global_value`, `route` |
| `MTGETPAGEOBJECTS` | Объекты по `json.filter.ck_parent` |
| `GETPAGEOBJECT` | JSON объекта по `json.filter.ck_page_object` |
| `MODIFY` | Тело modify объекта страницы |
| `MTGETSYSSETTINGS` | Настройки `t_sys_setting` |
| `METARESETCACHE` | Перечитать метаданные, нужна сессия |
| `MODIFYDEFAULTDEPARTMENT` | Подразделение и часовой пояс сессии |

Остальные имена ищутся в `t_query`. Нет запроса — ошибка. Для запроса с `cr_access` не `free` нужна сессия. Действие `cn_action` сверяется со списком действий сессии.

## Пример

```yaml
plugin:
  context:
  - name: essence
    path: /api
    plugin: essence
    sessionStore:
      plugin: database
      db:
        dataSource: core_session
    parameter:
      db:
        dataSource: core
      enableCache: true
```
