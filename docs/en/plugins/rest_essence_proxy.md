# rest_essence_proxy

- Type: Provider
- Folder: `plugins/rest_essence_proxy_provider`

Proxy to the Essence REST API. The path comes from the query body, otherwise from `modifyMethod`. An empty path is `REQUIRED_PARAM`. The current session id is appended as `session`.

Default method is GET. `Content-Type`, `Cookie`, and headers listed in `includeHeaderIn` are copied. Multipart is rebuilt from files and parameters.

Response 403 is `REQUIRED_AUTH`. A JSON array is returned as rows; an object with `statusCode` and `error` becomes an error. XML and `text/*` are placed in `response_data`. Anything else is a raw response.

`proxy` is a URL or JSON with a `url` field. `httpsAgent` is JSON: `rejectUnauthorized: false` disables server certificate verification; `ca`, `cert`, and `key` are a file path or the certificate or key itself; `passphrase` decrypts the key.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `defaultGateUrl` | string | | Base URL |
| `timeout` | integer | 660 | Timeout in seconds |
| `includeHeaderIn` | string | | Request headers, comma-separated |
| `includeHeaderOut` | string | | Response headers copied into the gateway response |
| `excludeHeaderOut` | string | | Response headers skipped on a raw response |
| `proxy` | string | | HTTP proxy |
| `httpsAgent` | long_string | | TLS JSON: certificates or `rejectUnauthorized: false` |

## Example

```yaml
plugin:
  provider:
  - name: essence_rest
    plugin: rest_essence_proxy
    context: essence
    parameter:
      defaultGateUrl: http://essence:8080/api
      includeHeaderIn: Authorization,X-Request-Id
```
