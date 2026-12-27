# proxy_transparent

- Type: Provider
- Folder: `plugins/proxy_transparent_provider`

Transparent HTTP proxy to another gateway. Method, query parameters, and request headers are copied. `Content-Encoding`, `Content-Length`, and `Transfer-Encoding` are not copied.

Body: multipart is rebuilt from fields `action`, `session`, `provider`, `query`, `plugin` and files; urlencoded uses the same fields; otherwise the parameter JSON is sent.

A JSON response is parsed as a gateway response: `success: false` with `err_code` becomes an error; rows come from `data`. Non-JSON is returned as a raw response with status and headers.

A URL or call error is `AUTH_CALL_REMOTE`.

`httpsAgent` is TLS JSON: `rejectUnauthorized: false` disables server certificate verification; `ca`, `cert`, and `key` are a file path or the certificate or key itself.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `gateUrl` | string | | Target gateway URL |
| `timeout` | integer | 660 | Timeout in seconds |
| `httpsAgent` | long_string | | TLS JSON: certificates or `rejectUnauthorized: false` |

## Example

```yaml
plugin:
  provider:
  - name: remote_gate
    plugin: proxy_transparent
    context: essence
    parameter:
      gateUrl: http://other-gate:8080/api
      timeout: 60
```
