# extractor_file_to_json

- Type: Data
- Folder: `plugins/extractor_file_to_json_data`

Parses an uploaded CSV, XLSX, or DBF and puts rows into the request JSON. Runs before the query.

Parameter `json` is required. Upload without a file is error `тело файла не найдено`. Supported types: `.csv`, `.xlsx`, `.dbf`. Any other type is an unknown file type error.

CSV columns are `A`, `B`, `C`… by index. Rows are split into packs of `rowSize`. `data[field name]` gets an object with `cv_file_guid`, `cv_file_mime`, `cv_file_name`, `page` (`sheet_index`, `extract_rows`, `num_pack`). An empty `cv_file_guid` is generated. The file is kept in plugin memory.

For single: `service.cv_action = D` deletes the stored file; otherwise the previously uploaded file is parsed again and written into `json`.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `csvDelimiter` | string | `;` | CSV delimiter |
| `rowSize` | integer | 500000 | Row pack size |

## Example

```yaml
plugin:
  data:
  - name: file_json
    plugin: extractor_file_to_json
    context: essence
    provider: meta
    parameter:
      csvDelimiter: ";"
      rowSize: 10000
```
