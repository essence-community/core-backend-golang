# opa_render

- Type: Data
- Folder: `plugins/opa_render_data`

Calls the external OPA binary: `opa eval -i input.json -d policy.rego`, plus `-d data.json` when data is present; the policy query is sent on stdin.

`before: true` evaluates before the query; otherwise after, over `jt_result` rows. Policy, input, data, and query are read from input parameters by path. If `final` is false and evaluation ran before the query, the result JSON is written to `jt_rego_result`. Otherwise the OPA result becomes the response: array, object, or `{opa: value}`.

Missing policy or input is error `-1`. `path` must point to an executable `opa`.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `path` | string | | Path to the OPA binary |
| `before` | boolean | false | Evaluate before the query |
| `final` | boolean | true | Return the result to the client |
| `politicPath` | string | `fvPolitic` | Path to policy text |
| `inputPath` | string | `fvInput` | Path to input |
| `dataPath` | string | `fvData` | Path to data |
| `queryPath` | string | `fvQuery` | Path to the Rego query |
| `resultPath` | string | `result.*.bindings` | Path in the `opa eval` response |
| `dataDefault` | string | | Default data |
| `queryDefault` | string | `result := data` | Default query |

## Example

```yaml
plugin:
  data:
  - name: opa
    plugin: opa_render
    context: essence
    provider: meta
    parameter:
      path: /usr/local/bin/opa
      before: false
      final: true
```
