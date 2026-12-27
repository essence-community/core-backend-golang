# default_pagination

- Тип: Data
- Папка: `plugins/default_pagination_data`

Добавляет пагинацию и макросы фильтра к потоковому запросу. Своих параметров нет. Бывший `PqAddedDefaultPaginationAndFilter`.

В `AfterInitQueryPerform` только для `stream`: исходное тело оборачивается в

```sql
select
  /*Pagination*/
  count(1) over() as jn_total_cnt,
  /*Data*/
  t.*
from (
  -- исходный SQL
) t
 where &FILTER
 order by &SORT
offset &OFFSET rows
 fetch first &FETCH rows only
```

Сами макросы этот плагин не подставляет. Их обрабатывает `prepare_query`. Пустое тело не меняется. Single-запросы не трогаются.

## Пример

```yaml
plugin:
  data:
  - name: pagination
    plugin: default_pagination
    context: essence
    provider: meta
    order: 1
  - name: preparequery
    plugin: prepare_query
    context: essence
    provider: meta
    require: true
    order: 2
```
