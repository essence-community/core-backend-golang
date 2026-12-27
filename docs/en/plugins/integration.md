# integration

- Type: Provider
- Folder: `plugins/integration_provider`

Runs an integration interface chain. Postgres and Oracle are selected by the `db.dataSource` type.

`InitContext` opens a connection and writes the parent walk into the query: a CTE on Postgres, `CONNECT BY` on Oracle. It then reads the chain rows. For cached `auth` the chain comes from `ResponseMetadata.interface` and the walk is not written. No rows returns `NOTFOUND_QUERY`.

Steps then go from the current interface to its parents. A step runs `cc_request`. If the first row contains `result`, the JSON is parsed:

- `cv_error` returns that row and stops the chain
- `cv_url_request` calls the external service and adds `json_response` and `headers_response` to the parameters
- without a URL the `result` row is an intermediate answer and the chain continues

If `cc_request` did not produce a stream answer and `cc_response` is set, `cc_response` runs with `cv_url_response`. A step without a `result` column returns the SQL stream and stops the chain.

The external call defaults to `POST`, body from `body`, timeout `timeout` in milliseconds. `session` is added to the URL. A network error returns `Ошибка вызова внешнего сервиса`. `httpsAgent` is TLS JSON: `rejectUnauthorized: false` disables server certificate verification; `ca`, `cert`, and `key` are a file path or the certificate or key itself.

## Parameters

| Key | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `db.dataSource` | string | yes | | Data source name |
| `proxy` | string | no | | Proxy URL or JSON with `host`, `port`, `auth` |
| `timeout` | integer | no | 660000 | External call timeout, milliseconds |
| `httpsAgent` | long_string | no | | TLS JSON: certificates or `rejectUnauthorized: false` |

## Example

```yaml
plugin:
  provider:
  - name: integration
    plugin: integration
    context: integration
    parameter:
      db:
        dataSource: core
      timeout: 660000
```
