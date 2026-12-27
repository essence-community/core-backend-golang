# core_semaphore

- Type: Event
- Folder: `plugins/core_semaphore_event`

Reads the GUI mask from `t_semaphore` (`ck_id = 'GUI_blocked'`) and calls `share.SetMask`. A value other than `0` blocks the UI.

The row is read at startup. A missing row or read error retries after 1 second.

Postgres: LISTEN `events`; a `t_semaphore` change applies `cn_value` from the payload or reloads the table. A broken LISTEN reconnects after 15 seconds.

Oracle: poll every 5 seconds.

## Parameters

| Key | Type | Required | Description |
| --- | --- | --- | --- |
| `db.dataSource` | string | yes | Postgres or Oracle source |

## Example

```yaml
plugin:
  event:
  - name: semaphore
    plugin: core_semaphore
    parameter:
      db:
        dataSource: core
```
