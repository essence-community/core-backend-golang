# encoder

- Type: Data
- Folder: `plugins/encoder_data`

Converts a value at a path. `before: true` (default) runs before the query; otherwise after, if `before` is false.

Conversion context: `jt_inparam`, `jt_query`, `jt_result`. Path `path` may list several alternatives separated by commas. Encoding type is `typeEncode` or the value at `typeEncodePath`.

| Code | Conversion |
| --- | --- |
| `1` | JSON/object → YAML |
| `2` | YAML → JSON |
| `3` | JSON/object → XML |
| `4` | XML → JSON |
| `5` | XML → YAML |
| `6` | YAML → XML |
| `7` | Base64 encode |
| `8` | Base64 decode |

Without `final`, the result is written back: `jt_query` replaces the body, `jt_inparam.*` replaces an input parameter. With `final`, download returns a file (`output.yaml` / `output.json` / `output.xml` / `output.txt`); otherwise the value is stored at `finalPath`.

Missing input or type is error `-1` `Not found require params`.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `typeEncode` | string | | Conversion code |
| `typeEncodePath` | string | | Path to the code |
| `path` | string | | Path to the value |
| `before` | boolean | true | Before the query |
| `final` | boolean | false | Return the result to the client |
| `finalPath` | string | `jt_return_form_data.output` | Path in the result row |

## Example

```yaml
plugin:
  data:
  - name: to_yaml
    plugin: encoder
    context: essence
    provider: meta
    parameter:
      typeEncode: "1"
      path: jt_query
      before: true
```
