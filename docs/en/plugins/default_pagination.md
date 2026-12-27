# default_pagination

- Type: Data
- Folder: `plugins/default_pagination_data`

Adds pagination and filter macros to a stream query. No class parameters. Former `PqAddedDefaultPaginationAndFilter`.

In `AfterInitQueryPerform`, stream only: the original body is wrapped as

```sql
select
  /*Pagination*/
  count(1) over() as jn_total_cnt,
  /*Data*/
  t.*
from (
  -- original SQL
) t
 where &FILTER
 order by &SORT
offset &OFFSET rows
 fetch first &FETCH rows only
```

This plugin does not substitute the macros. `prepare_query` does that. An empty body is left unchanged. Single queries are not touched.

## Example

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
