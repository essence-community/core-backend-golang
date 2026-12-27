# database

- Type: Provider
- Folder: `plugins/database_provider`

Runs the query body SQL on a Postgres or Oracle source. The source name is `db.dataSource` from the root [`dataSource`](../datasource.md) list. The connection is opened in `InitContext` and stored on the query.

`ProcessSingle` honours `timeout` when it is set. `ProcessStream` uses the request context without that timeout.

With `core: true` the provider compares `pkg_json_user` hashes (`hash_user`, `hash_user_action`, `hash_user_department`) with the session cache. If the hashes are stale, all users are loaded from the session store and Core authorization temp-table procedures are called. The session store must implement `LoadAllUsers`.

## Parameters

| Key | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `db.dataSource` | string | yes | | Data source name |
| `timeout` | string | no | | Single-query timeout, a duration such as `30m` |
| `core` | boolean | no | false | Initialize Core temp tables |

If `timeout` is set but cannot be parsed, 30 minutes is used.

## Example

```yaml
plugin:
  provider:
  - name: meta
    plugin: database
    context: essence
    parameter:
      db:
        dataSource: core
      core: true
      timeout: 5m
```
