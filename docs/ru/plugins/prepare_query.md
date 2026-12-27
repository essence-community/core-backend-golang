# prepare_query

- Тип: Data
- Папка: `plugins/prepare_query_data`

Подставляет в SQL макросы фильтра, сортировки и пагинации. Работает в `AfterInitQueryPerform`.

Макросы:

| Макрос | Источник | По умолчанию |
| --- | --- | --- |
| `&FETCH` | `fetchPath` | 1000 |
| `&OFFSET` | `offsetPath` | 0 |
| `&FILTER` | `filterPath` | `1 = 1` |
| `&SORT` | `orderPath` | `1 ASC` |

Значения читаются из JSON-параметра `jsonField`. Элемент фильтра: `property`, `operator`, `value`, необязательные `datatype` и `format`. Имя свойства — `[A-z0-9_$]{2,30}`. Операторы: `gt`, `ge`, `lt`, `le`, `eq`, `ne`, `like`, `not like`, `null`, `not null`, `in`, `not in` и символьные аналоги. Для дат `gt`/`lt` становятся `>=`/`<=`. Даты обрезаются `date_trunc` / `trunc` по типу соединения.

Блоки `/*##path*/ ... /*path##*/` удаляются, если путь в JSON пуст или отсутствует.

Если имя запроса равно `queryModify` и `enableModify` истинен, тело оборачивается вызовом функции: Postgres `select body(:sess_ck_id, :sess_session, :json)`, Oracle — анонимный блок с `:result`.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `jsonField` | string | `json` | Поле JSON |
| `fetchPath` | string | `filter.jn_fetch` | Путь fetch |
| `offsetPath` | string | `filter.jn_offset` | Путь offset |
| `filterPath` | string | `filter.jl_filter` | Путь фильтра |
| `orderPath` | string | `filter.jl_sort` | Путь сортировки |
| `enableModify` | boolean | true | Оборачивать Modify |
| `queryModify` | string | `MODIFY` | Имя запроса Modify |

## Пример

```yaml
plugin:
  data:
  - name: preparequery
    plugin: prepare_query
    context: essence
    provider: meta
    require: true
    order: 2
```
