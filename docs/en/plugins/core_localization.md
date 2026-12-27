# core_localization

- Type: Event
- Folder: `plugins/core_localization_event`

Listens on Postgres channel `events`. The source must be Postgres, otherwise error `localization requires postgres`.

If the payload names a table with suffix `t_localization`, every WebSocket client receives:

```json
[{"data": ..., "event": "localization"}]
```

A broken LISTEN reconnects after 15 seconds.

Notifications: WebSocket, subprotocol `notification`, query `session`.

## Parameters

| Key | Type | Required | Description |
| --- | --- | --- | --- |
| `db.dataSource` | string | yes | Postgres source |

## Example

```yaml
plugin:
  event:
  - name: localization
    plugin: core_localization
    parameter:
      db:
        dataSource: core
```
