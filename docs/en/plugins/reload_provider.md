# reload_provider

- Type: Scheduler
- Folder: `plugins/reload_provider_scheduler`

On a schedule, drops a provider instance: `share.DropProvider(contextName, providerName)`. The next request recreates the provider.

The job runs only if the scheduler record has `enable: true` and `cron`. Seconds in cron are optional. For a cluster the record can set [`shedlock`](../README.md#shedlock): a Postgres source, table, and lock fields. The section does not go in `parameter`.

## Parameters

| Key | Type | Required | Description |
| --- | --- | --- | --- |
| `providerName` | string | yes | Provider instance name |
| `contextName` | string | yes | Context name |

The class `ParamsInfo` is extended with the `shedlock` description. In YAML the section stays on the scheduler record, not in `parameter`.

## Example

```yaml
plugin:
  scheduler:
  - name: reload_meta
    plugin: reload_provider
    enable: true
    cron: "0 */10 * * * *"
    shedlock:
      db:
        dataSource: core
      table: s_mt.t_lock
      idField: ck_id
      hostField: cv_host
      dateField: ct_lock
      lockInterval: 5m
    parameter:
      providerName: meta
      contextName: essence
```
