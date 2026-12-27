# integration_context

- Type: Context
- Folder: `plugins/integration_context`

Integration interface context. The query name is looked up in `t_interface` case-insensitively. Postgres and Oracle are supported.

Cache is on by default: `Init` runs `select q.* from t_interface q`. `disableCache: true` disables the snapshot; each request then reads the row by `ck_id`.

A regular interface requires a session and action `cn_action` in the action list. Type `auth` does not require a session. The context does not write the parent walk into the query body: the `integration` provider sets it in `InitContext`. From cache, `auth` uses `cc_request` as the body.

Action by `ck_d_interface`:

| Type | Gateway action |
| --- | --- |
| `select`, `streamselect` | stream |
| `dml`, `streamdml` | single |
| `auth` | auth |
| `file`, `file_download` | download |
| `upload`, `file_upload` | upload |

The interface row is stored in `ResponseMetadata.interface`. The `cc_request` / `cc_response` chain is executed by the `integration` provider.

## Parameters

| Key | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `db.dataSource` | string | yes | | Data source name |
| `disableCache` | boolean | no | false | Do not cache `t_interface` |

The class `ParamsInfo` is extended with the `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize`, and `lvlLogger` description. In YAML they stay on the context record.

## Example

```yaml
plugin:
  context:
  - name: integration
    path: /integration
    plugin: integration_context
    parameter:
      db:
        dataSource: core
      disableCache: false
```
