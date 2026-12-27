# check_essence_update

- Type: Event
- Folder: `plugins/check_essence_update_event`

Watches `s_mt.t_page_update_history` and calls `share.ReloadEssence` when rows newer than the mark appear. Postgres is required.

At startup the mark is `CURRENT_TIMESTAMP`. Then polling uses `timeoutTimer` in milliseconds. `enableListen: true` also listens on channel `events` and checks history when `t_page_update_history` changes.

After processing, the mark moves to `ct_change` of the last row.

## Parameters

| Key | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `db.dataSource` | string | yes | | Postgres source |
| `timeoutTimer` | integer | no | 5000 | Poll interval in milliseconds |
| `enableListen` | boolean | no | false | Persistent LISTEN |

## Example

```yaml
plugin:
  event:
  - name: essence_update
    plugin: check_essence_update
    parameter:
      db:
        dataSource: core
      timeoutTimer: 5000
      enableListen: true
```
