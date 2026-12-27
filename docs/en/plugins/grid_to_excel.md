# grid_to_excel

- Type: Data
- Folder: `plugins/grid_to_excel_data`

Builds XLSX from result rows when the request has `jsonbc`. No class parameters.

`jsonbc` is JSON:

| Field | Purpose |
| --- | --- |
| `excelname` | File name without extension |
| `cv_displayed` | Title and sheet name |
| `columns` | Columns: `column`, `cv_displayed`, `datatype`, `format`, `decimalprecision`, `currencysign` |

`column` may be a dotted path. The first row is headers, then data, autofilter, width 30. File name: parameter `excelname`, else `jsonbc.excelname`, else `export_excel`. The response is an xlsx file.

Empty `jsonbc`, JSON error, or empty `columns` leave the original result.

## Example

```yaml
plugin:
  data:
  - name: excel
    plugin: grid_to_excel
    context: essence
    provider: meta
```
