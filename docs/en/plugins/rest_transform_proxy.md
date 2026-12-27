# rest_transform_proxy

- Type: Provider
- Folder: `plugins/rest_transform_proxy_provider`

REST proxy with a JS transform (`share/script`). The query body or `modifyMethod` is evaluated into a call object. An empty body is `REQUIRED_PARAM`.

Call object fields:

| Field | Purpose |
| --- | --- |
| `url` | URL; if empty, `defaultGateUrl` plus the query name |
| `method` | HTTP method |
| `timeout` | Call timeout in milliseconds |
| `headers` | Headers |
| `json` | JSON body |
| `form` | form-urlencoded |
| `resultPath` | Path in the JSON response |
| `resultParse`, `resultParseAsync` | JS over the result |
| `resultRowParse`, `resultRowParseAsync` | JS over a row |
| `breakExecute`, `breakExecuteAsync` | Stop before the call |
| `breakResult`, `breakResultAsync` | Stop after the response |
| `proxyResult` | Return the raw response to the client |
| `httpsAgent` | TLS JSON or object for this call; overrides the provider parameter |

The expression can use input parameters and `callRequest(cfg, name)` — a nested call; the same `name` returns the cached response. After the response, globals include `rows`, `jt_result`, `jt_response_status`, `jt_response_headers`.

If the call object has `httpsAgent` after parsing, that value is used. Otherwise the provider `httpsAgent` setting is used. `rejectUnauthorized: false` disables server certificate verification. `ca`, `cert`, and `key` are a file path or the certificate or key itself.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `defaultGateUrl` | string | | Base URL |
| `timeout` | integer | 660 | Client timeout in seconds |
| `defaultIncludeHeader` | string | | Incoming request headers, comma-separated |
| `extraParam` | long_string | | JSON query parameters |
| `extraHeaderIn` | long_string | | JSON extra headers |
| `httpsAgent` | long_string | | TLS JSON: certificates or `rejectUnauthorized: false` |

## Example

```yaml
plugin:
  provider:
  - name: rest_xform
    plugin: rest_transform_proxy
    context: essence
    parameter:
      defaultGateUrl: http://api.example
      extraHeaderIn: '{"Accept":"application/json"}'
```
