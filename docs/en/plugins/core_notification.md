# core_notification

- Type: Event
- Folder: `plugins/core_notification_event`

Delivers notifications to users with an open WebSocket.

Periodically (`timeoutTimer`, default 5 seconds) and on LISTEN of `t_notification` on Postgres, unsent notifications are read. Postgres uses `pkg_json_notification.f_get_notification` for the WS user list. Oracle reads `t_notification` rows in the `sysdate` window, only for WS users.

Message `cv_message`:

| Field | Client event | `cl_sent` |
| --- | --- | --- |
| `export_excel` | `export_excel`, URL | 2 |
| `reloadpageobject` | `reloadpageobject` | 2 |
| otherwise | `notification` | 2 |

An empty message is marked sent without delivery. Status is written through `f_modify_notification`.

`authProvider` limits the WS user list to that session provider.

## Parameters

| Key | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `db.dataSource` | string | yes | | Postgres or Oracle source |
| `authProvider` | string | no | | Auth provider name |
| `timeoutTimer` | integer | no | 5 | Poll interval in seconds |

## Example

```yaml
plugin:
  event:
  - name: notification
    plugin: core_notification
    parameter:
      db:
        dataSource: core
      authProvider: core_auth
      timeoutTimer: 5
```
