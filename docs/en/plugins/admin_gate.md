# admin_gate

- Type: Provider
- Folder: `plugins/admin_gate_provider`

Gateway admin provider. No class parameters. Query names are compared case-insensitively. An unknown name returns `NOTFOUND_QUERY`.

## Read queries

| Name | Response |
| --- | --- |
| `gtGetBoolean` | `true` / `false` |
| `gtGetUsers` | Users from context stores |
| `gtGetSessions` | Sessions, at most 20 rows |
| `gtGetServers` | Server list |
| `gtGetConfProviders`, `gtGetConfigs`, `gtGetConfPlugins`, `gtGetEvent`, `gtGetSchedulers` | Config records of the matching section |
| `gtGetInitedProviders` | Provider names plus `all` |
| `gtGetPluginsClass`, `gtGetProvidersClass`, `gtGetConfigClass`, `gtGetSchedulerClass`, `gtGetEventClass` | Plugin classes |
| `gtGetProviderSetting`, `gtGetContextSetting`, `gtGetPluginSetting`, `gtGetSchedulerSetting`, `gtGetEventSetting` | Instance settings form. For scheduler the form includes `shedlock` from the record. For context it includes `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize`, and `lvlLogger` |
| `gtGetConfQuery` | Empty list |

Lists are filtered and sorted by request parameters.

## Modify and reset

`modify` changes a config section. The section comes from the query body, `queryStr`, or the `query` parameter: `dbContexts`, `dbProviders`, `dbPlugins`, `dbEvents`, `dbSchedulers`. Action is `service.cv_action`: insert, update, delete. `dbQuerys` is not supported. Passwords on the form are masked. For scheduler, `cl_enable` and `cv_cron` are also stored as `enable` and `cron`. `shedlock` from the form is saved on the record, not in `parameter`. For context, `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize`, and `lvlLogger` are also saved on the record.

`gtResetProvider`, `gtResetAllProvider`, `gtResetConfig`, `gtResetAllConfig`, `gtResetDefaultConfig` reset instances.

`gtRestartGate`, `gtRestartFullGate`, `gtReloadPluginsClass`, `gtReloadProvidersClass`, `gtReloadConfigClass`, `gtResetScheduler`, `gtResetAllScheduler` return `NOT_IMPLEMENTED`.

## Example

```yaml
plugin:
  provider:
  - name: admin
    plugin: admin_gate
    context: essence
    parameter: {}
```
