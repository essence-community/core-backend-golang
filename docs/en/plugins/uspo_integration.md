# uspo_integration

- Type: Data
- Folder: `plugins/uspo_integration_data`

Integration with the USPO report server.

Query name `queryNotification` and single: session is taken from incoming JSON, and a notification JSON is written to the query (`export_excel` URL or codes `47`/`50`). A session from the message is accepted if the request has none.

If input contains `exportexcel`, the plugin queues an Excel export and returns URL `prefixPath/queueId/session`.

Single with `service.cv_action`:

- `I` — `ck_d_format`, `ck_report`, `cl_online` are required. POST `{urlReceiver}/accept`. For `cl_online` the status is polled. Response: `ck_id`, `cv_url`, `cv_error`.
- `D` — POST `{urlReceiver}/queue-delete`.

Empty `ck_d_format` on insert returns error `900` without throwing. For `csv`, `REPORT_LOCALE=en_EN` is added to parameters.

`httpsAgent` is TLS JSON for report server calls: `rejectUnauthorized: false` disables server certificate verification; `ca`, `cert`, and `key` are a file path or the certificate or key itself.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `urlReceiver` | string | | Report server URL |
| `prefixPath` | string | | Download URL prefix |
| `queryNotification` | string | | Notification callback query name |
| `callBackUrl` | string | | Gateway callback URL |
| `exportUrl` | string | | Excel export report id |
| `maxExcelRows` | integer | 50000 | Excel row limit |
| `httpsAgent` | long_string | | TLS JSON: certificates or `rejectUnauthorized: false` |

## Example

```yaml
plugin:
  data:
  - name: uspo
    plugin: uspo_integration
    context: essence
    provider: meta
    parameter:
      urlReceiver: http://print:8080
      prefixPath: /reports
      callBackUrl: http://ungate:8080/api
      queryNotification: ReportNotify
      maxExcelRows: 50000
```
