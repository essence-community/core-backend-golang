# prepare_query

- Type: Data
- Folder: `plugins/prepare_query_data`

Substitutes filter, sort, and pagination macros into SQL. Runs in `AfterInitQueryPerform`.

Macros:

| Macro | Source | Default |
| --- | --- | --- |
| `&FETCH` | `fetchPath` | 1000 |
| `&OFFSET` | `offsetPath` | 0 |
| `&FILTER` | `filterPath` | `1 = 1` |
| `&SORT` | `orderPath` | `1 ASC` |

Values are read from JSON parameter `jsonField`. A filter item has `property`, `operator`, `value`, and optional `datatype` and `format`. Property names match `[A-z0-9_$]{2,30}`. Operators: `gt`, `ge`, `lt`, `le`, `eq`, `ne`, `like`, `not like`, `null`, `not null`, `in`, `not in`, and symbolic aliases. For dates, `gt`/`lt` become `>=`/`<=`. Dates are truncated with `date_trunc` / `trunc` by connection type.

Blocks `/*##path*/ ... /*path##*/` are removed if the JSON path is empty or missing.

If the query name equals `queryModify` and `enableModify` is true, the body is wrapped in a function call: Postgres `select body(:sess_ck_id, :sess_session, :json)`, Oracle an anonymous block with `:result`.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `jsonField` | string | `json` | JSON field |
| `fetchPath` | string | `filter.jn_fetch` | Fetch path |
| `offsetPath` | string | `filter.jn_offset` | Offset path |
| `filterPath` | string | `filter.jl_filter` | Filter path |
| `orderPath` | string | `filter.jl_sort` | Sort path |
| `enableModify` | boolean | true | Wrap Modify |
| `queryModify` | string | `MODIFY` | Modify query name |

## Example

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
