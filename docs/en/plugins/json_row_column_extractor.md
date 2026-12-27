# json_row_column_extractor

- Type: Data
- Folder: `plugins/json_row_column_extractor_data`

Expands JSON from a result column into row fields. Runs in `AfterQueryExecutePerform` for a successful result and a gateway error result.

The first matching column from `columns` is chosen from the first row. The value is an object, array, or JSON string. An object is merged into the row and the column is removed. An array of objects yields several rows; other fields of the original row are copied. Non-JSON leaves the row as is.

If `extractSingleColumn` is true and the row has exactly one JSON column, that column is expanded.

## Parameters

| Key | Type | Description |
| --- | --- | --- |
| `columns` | string | Column names, comma-separated |
| `extractSingleColumn` | boolean | Expand a single JSON column |

## Example

```yaml
plugin:
  data:
  - name: json_extract
    plugin: json_row_column_extractor
    context: essence
    provider: meta
    parameter:
      columns: json,cv_payload
      extractSingleColumn: true
```
