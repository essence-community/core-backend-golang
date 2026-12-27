# essence_report_integration

- Type: Data
- Folder: `plugins/essence_report_integration_data`

Integration with the Essence report server. Without parameter `json` it does nothing.

If input contains `exportexcel`, an Excel export is queued: POST `{urlReceiver}/execute`, response `ck_id`, `cv_url_response`, `cv_error`.

Download reads the report file from JSON.

Single:

- `I` — `ck_report` and `cl_online` are required; empty `ck_d_format` returns error `900`. POST `{urlReceiver}/execute`. Response `ck_id`, `cv_url` (`prefixPath/id/session`), `cv_error`.
- `D` — DELETE `{urlReceiver}/execute?session&ck_queue`.

`success != true` from the report server is error `-1` with `cv_message`.

Unlike `uspo_integration`, there is no `queryNotification` and the receiver contract differs (`/execute`, fields `ck_format`, `cct_parameter`).

`httpsAgent` is TLS JSON for report server calls: `rejectUnauthorized: false` disables server certificate verification; `ca`, `cert`, and `key` are a file path or the certificate or key itself.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `urlReceiver` | string | | Report server URL |
| `prefixPath` | string | | Download URL prefix |
| `callBackUrl` | string | | Gateway callback URL |
| `exportUrl` | string | | Excel export report id |
| `maxExcelRows` | integer | 50000 | Excel row limit |
| `httpsAgent` | long_string | | TLS JSON: certificates or `rejectUnauthorized: false` |

## Example

```yaml
plugin:
  data:
  - name: reports
    plugin: essence_report_integration
    context: essence
    provider: meta
    parameter:
      urlReceiver: http://report:8080
      prefixPath: /reports
      callBackUrl: http://ungate:8080/api
```
